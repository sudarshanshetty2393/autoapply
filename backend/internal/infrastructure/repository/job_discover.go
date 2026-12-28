package repository

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// JobFilter is a Find jobs search. Empty fields don't filter.
type JobFilter struct {
	Text      string   // words that must all appear in the title or the company's name
	Skill     string   // a skill the job mentions
	Kinds     []string // any of these kinds of work; Software adds plain software titles
	Software  bool
	Levels    []string
	Cities    []string
	WorkModes []string
	MaxYears  *int // jobs asking for at most this many years to start
	CompanyId string
	// OpenedBy: company names are searched, and companies narrowed to, only among jobs this user opened
	OpenedBy   string
	SavedBy    string // only jobs this user saved
	FollowedBy string // only jobs at companies this user follows
	IndiaOnly  bool
	PostedFrom time.Time
	NewSince   time.Time // jobs that came in after this (and, with FollowedBy, after the user followed the company)
	NewUntil   time.Time // … and up to this
	SeenFrom   time.Time // jobs not on their board since this are left out
}

// JobBrief is what scoring a job needs.
type JobBrief struct {
	Id         string
	CompanyId  string
	DedupHash  string
	Title      string
	Kinds      pq.StringArray `gorm:"type:text[]"`
	Software   bool
	Level      string
	ExpMin     *int
	ExpMax     *int
	Skills     pq.StringArray `gorm:"type:text[]"`
	MustSkills pq.StringArray `gorm:"type:text[]"` // the AI's must-haves, when it has read the job
	PostedAt   time.Time
}

func (f JobFilter) followed(q *gorm.DB) *gorm.DB {
	if f.FollowedBy != "" {
		q = q.Joins("JOIN company_follows w ON w.company_id = j.company_id AND w.user_id = ?", f.FollowedBy)
	}
	if !f.NewSince.IsZero() {
		q = q.Where("j.first_seen_at > ? AND j.first_seen_at <= ?", f.NewSince, f.NewUntil)
		if f.FollowedBy != "" { // a company's whole board isn't news the day it is followed
			q = q.Where("j.first_seen_at > w.created_at")
		}
	}

	return q
}

// named narrows to a company and to words of titles and company names, telling nothing about the company of a job that
// OpenedBy hasn't opened.
func (f JobFilter) named(q *gorm.DB) *gorm.DB {
	if f.CompanyId != "" {
		q = q.Where("j.company_id = ?", f.CompanyId)
	}
	if f.OpenedBy != "" && (f.CompanyId != "" || f.FollowedBy != "") {
		q = q.Where(openedJob, f.OpenedBy)
	}
	words := strings.Fields(f.Text)
	if len(words) > 0 {
		q = q.Joins("JOIN companies c ON c.id = j.company_id")
	}
	for _, w := range words {
		like := "%" + likeEscaper.Replace(w) + "%"
		if f.OpenedBy != "" {
			q = q.Where("(j.title ILIKE ? OR (c.name ILIKE ? AND "+openedJob+"))", like, like, f.OpenedBy)
		} else {
			q = q.Where("(j.title ILIKE ? OR c.name ILIKE ?)", like, like)
		}
	}

	return q
}

func (u jobRepository) Discover(ctx context.Context, f JobFilter, db *gorm.DB) ([]JobBrief, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	q := tx.WithContext(ctx).Table("jobs j").
		Select(`j.id, j.company_id, j.dedup_hash, j.title, j.kinds, j.software, j.level, j.exp_min, j.exp_max, j.skills,
			a.must_have_skills AS must_skills, COALESCE(j.posted_at, j.first_seen_at) AS posted_at`).
		Joins("LEFT JOIN jd_analyses a ON a.jd_hash = j.jd_hash AND a.deleted_at IS NULL").
		Where("j.status = ? AND j.deleted_at IS NULL AND j.facts_read", jobstatusenum.OPEN)
	if f.SavedBy != "" {
		q = q.Joins("JOIN saved_jobs s ON s.job_id = j.id AND s.user_id = ?", f.SavedBy)
	}
	q = f.followed(q)
	if f.IndiaOnly {
		q = q.Where("j.in_india")
	}
	if !f.PostedFrom.IsZero() {
		q = q.Where("COALESCE(j.posted_at, j.first_seen_at) >= ?", f.PostedFrom)
	}
	if !f.SeenFrom.IsZero() {
		q = q.Where("j.last_seen_at >= ?", f.SeenFrom)
	}
	switch {
	case len(f.Kinds) > 0 && f.Software:
		q = q.Where("(j.kinds && ? OR (j.software AND cardinality(j.kinds) = 0))", pq.StringArray(f.Kinds))
	case len(f.Kinds) > 0:
		q = q.Where("j.kinds && ?", pq.StringArray(f.Kinds))
	}
	if len(f.Levels) > 0 {
		q = q.Where("j.level IN ?", f.Levels)
	}
	if len(f.Cities) > 0 {
		q = q.Where("j.cities && ?", pq.StringArray(f.Cities))
	}
	if len(f.WorkModes) > 0 {
		q = q.Where("j.work_mode IN ?", f.WorkModes)
	}
	if f.MaxYears != nil {
		q = q.Where("(j.exp_min IS NULL OR j.exp_min <= ?)", *f.MaxYears)
	}
	if f.Skill != "" {
		q = q.Where("j.skills @> ?", pq.StringArray{f.Skill})
	}
	q = f.named(q)

	var out []JobBrief
	if err := q.Scan(&out).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "searching jobs failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "searching jobs failed")
	}

	return out, nil
}

// openedJob: the user spent a job or match view on the job (plan_uses).
const openedJob = `EXISTS (SELECT 1 FROM plan_uses o WHERE o.user_id = ? AND o.item_id = j.id
	AND o.feature IN ('JOB_VIEWS', 'MATCH_VIEWS'))`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

var applyTail = regexp.MustCompile(`(?i)/(apply|application|thanks)/?$`)

func (u jobRepository) FindOpenByURL(ctx context.Context, rawURL string, db *gorm.DB) (string, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	page, _, _ := strings.Cut(strings.TrimSpace(rawURL), "#")
	link, query, _ := strings.Cut(page, "?")
	link = strings.TrimSuffix(applyTail.ReplaceAllString(link, ""), "/")
	// Greenhouse embedded in a company's own page names the job in the query
	values, _ := url.ParseQuery(query)
	id, site := values.Get("gh_jid"), ""
	parsed, _ := url.Parse(link)
	if parsed != nil {
		site = strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	}
	greenhouse := id != "" || strings.HasSuffix(site, "greenhouse.io")
	if id == "" {
		id = link[strings.LastIndex(link, "/")+1:]
	}

	where, args := "rtrim(split_part(apply_url, chr(63), 1), '/') = ?", []any{link}
	if len(id) >= minJobIdLength && strings.ContainsAny(id, "0123456789") {
		// an id only names a job on its own site (Greenhouse numbers its jobs across every company)
		if greenhouse {
			where, args = "("+where+" OR external_id = ? AND ats = ?)", append(args, id, atsenum.GREENHOUSE)
		} else if site != "" {
			where = "(" + where + " OR external_id = ? AND split_part(apply_url, '/', 3) IN (?, ?))"
			args = append(args, id, site, "www."+site)
		}
	}
	var ids []string
	err := tx.WithContext(ctx).Table("jobs").Where("status = ? AND deleted_at IS NULL", jobstatusenum.OPEN).Where(where, args...).
		Limit(1).Pluck("id", &ids).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "finding a job by its link failed: %v", err)
		return "", httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "finding the job failed")
	}
	if len(ids) == 0 {
		return "", nil
	}

	return ids[0], nil
}

const minJobIdLength = 6

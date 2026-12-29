// Package discover is Find jobs: every open job we read, scored for the user's resume at once (no AI), whether or not
// it passes their search. Any job can be saved, put into their matches (where tailoring and approval live), read
// against the resume by the AI, or written about (cover letter, referral messages).
package discover

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	MsgJobNotFound  = "job not found"
	MsgJobClosed    = "this job has closed"
	MsgNeedResume   = "confirm a resume and its skills first, so jobs can be checked against it"
	MsgNotRead      = "your resume hasn't been read yet; try again in a few minutes"
	MsgAIBusy       = "the AI is busy right now; try again in a minute"
	MsgPasteText    = "we don't have this job yet; paste its description to check it"
	MsgTextTooShort = "paste the whole job description (at least a few lines)"

	unlistedTier    = 4
	minCheckedWords = 30
	hoursPerDay     = 24
	hour            = time.Hour
)

type DiscoverService interface {
	List(ctx context.Context, userId string, req ListRequest) (ListResponse, httperror.AppError)
	Get(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError)
	Open(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError)
	Compare(ctx context.Context, userId string, jobId string, resumeId string) (CompareResponse, httperror.AppError)
	Save(ctx context.Context, userId string, jobId string, saved bool) httperror.AppError
	Follow(ctx context.Context, userId string, companyId string, follow bool) httperror.AppError
	Followed(ctx context.Context, userId string) (FollowedResponse, httperror.AppError)
	SendFollowAlerts(ctx context.Context, alerts Alerts) httperror.AppError
	Pick(ctx context.Context, userId string, jobId string) (PickResponse, httperror.AppError)
	Review(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError)
	Check(ctx context.Context, userId string, req CheckRequest) (CheckResponse, httperror.AppError)
	Draft(ctx context.Context, userId string, jobId string, req DraftRequest) (DraftResponse, httperror.AppError)
	AskReferral(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError)
	RewriteReferral(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError)
	EditReferral(ctx context.Context, userId string, jobId string, req ReferralTexts) (ReferralResponse, httperror.AppError)
	MarkPerson(ctx context.Context, userId string, jobId string, req MarkPersonRequest) (ReferralResponse, httperror.AppError)
}

// AI writes drafts and finds people to ask.
type AI interface {
	CanFindPeople() bool
	FindPeople(ctx context.Context, req llm.PeopleRequest) ([]llm.Person, error)
	HasLLM() bool
	WriteDraft(ctx context.Context, req llm.DraftRequest) (llm.Draft, string, error)
}

// Reviewer reads a resume against a job in full (matching).
type Reviewer interface {
	ReviewFit(ctx context.Context, args queue.FitReviewArgs) error
}

// Handlers says which job boards the bot can fill.
type Handlers interface {
	HasHandler(ats atsenum.ATS) bool
}

// Resumes gives the user's contact line.
type Resumes interface {
	Contact(ctx context.Context, userId string) resumedoc.Contact
}

// Files removes stored files (a tailored resume a match no longer uses).
type Files interface {
	Delete(ctx context.Context, key string) httperror.AppError
}

type discoverService struct {
	repo     repository.Repository
	jobQueue queue.JobQueue
	ai       AI
	reviewer Reviewer
	handlers Handlers
	resumes  Resumes
	files    Files
	plans    plan.Gate
	settings Settings
	now      func() time.Time
}

func NewDiscoverService(
	repo repository.Repository, jobQueue queue.JobQueue, ai AI, reviewer Reviewer, handlers Handlers, resumes Resumes,
	files Files, plans plan.Gate, settings Settings,
) DiscoverService {
	return &discoverService{
		repo: repo, jobQueue: jobQueue, ai: ai, reviewer: reviewer, handlers: handlers, resumes: resumes, files: files,
		plans: plans, settings: settings, now: time.Now,
	}
}

// person is the user's resume in use (their default, else the oldest active one); ok is false when none is ready.
func (s *discoverService) person(ctx context.Context, userId string) (person, *entity.ResumeVersion, bool, httperror.AppError) {
	resumes, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
	if err != nil {
		return person{}, nil, false, err
	}
	for _, r := range resumes {
		if r.CurrentVersionId == nil {
			continue
		}
		v, err := s.repo.ResumeVersionRepository.GetById(ctx, *r.CurrentVersionId, nil)
		if err != nil {
			return person{}, nil, false, err
		}
		if v == nil {
			continue
		}

		return personOf(r, *v), v, true, nil
	}

	return person{}, nil, false, nil
}

func personOf(r entity.Resume, v entity.ResumeVersion) person {
	list := []string(r.Skills)
	if r.SkillsConfirmedAt == nil || len(list) == 0 {
		list = v.SuggestedSkills
	}
	focus := ""
	if v.FocusRole != nil {
		focus = *v.FocusRole
	}
	p := newPerson(r.RoleTags, focus, list, v.FocusExperienceYears)
	p.resumeId, p.versionId, p.name = r.ID, v.ID, r.Name

	return p
}

type scored struct {
	repository.JobBrief
	score
}

func (s *discoverService) List(ctx context.Context, userId string, req ListRequest) (ListResponse, httperror.AppError) {
	filter, err := s.filter(ctx, userId, req)
	if err != nil {
		return ListResponse{}, err
	}
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return ListResponse{}, err
	}
	if !access.All(featureenum.JOB_VIEWS) { // a search by company must not tell whose the locked jobs are
		filter.OpenedBy = userId
	}
	p, _, ready, err := s.person(ctx, userId)
	if err != nil {
		return ListResponse{}, err
	}
	briefs, err := s.repo.JobRepository.Discover(ctx, filter, nil)
	if err != nil {
		return ListResponse{}, err
	}

	reviews := map[string]int{}
	if ready {
		if reviews, err = s.repo.FitReviewRepository.Scores(ctx, userId, p.versionId, nil); err != nil {
			return ListResponse{}, err
		}
	}

	resp := ListResponse{Jobs: []JobCard{}, Page: max(req.Page, 1), PageSize: s.settings.PageSize, ResumeName: p.name}
	// of a job listed twice, always the same posting: the newest
	slices.SortFunc(briefs, func(a, b repository.JobBrief) int {
		return cmp.Or(b.PostedAt.Compare(a.PostedAt), cmp.Compare(a.Id, b.Id))
	})
	list, seen := make([]scored, 0, len(briefs)), map[string]bool{}
	for _, b := range briefs {
		if seen[b.DedupHash] { // the same job listed twice by the company
			continue
		}
		seen[b.DedupHash] = true
		row := scored{JobBrief: b, score: score{have: []string{}, missing: []string{}}}
		if ready {
			row.score = p.score(b)
			if review, ok := reviews[b.Id]; ok {
				row.score = row.withReview(review, s.settings.FitWeight)
			}
		}
		if row.total < req.MinFit {
			continue
		}
		switch label(row.total) {
		case Strong:
			resp.Strong++
		case Good:
			resp.Good++
		case Fair:
			resp.Fair++
		}
		list = append(list, row)
	}

	slices.SortFunc(list, func(a, b scored) int {
		if req.Sort != "new" && a.total != b.total {
			return cmp.Compare(b.total, a.total)
		}
		return cmp.Or(b.PostedAt.Compare(a.PostedAt), cmp.Compare(a.Id, b.Id))
	})

	resp.Total = len(list)
	from := min((resp.Page-1)*resp.PageSize, len(list))
	resp.Jobs, err = s.cards(ctx, userId, list[from:min(from+resp.PageSize, len(list))])

	return resp, err
}

// filter turns the request into a search; Mine fills what the request leaves open from the user's own search.
func (s *discoverService) filter(ctx context.Context, userId string, req ListRequest) (repository.JobFilter, httperror.AppError) {
	now := s.now()
	days := req.Days
	if days == 0 {
		days = s.settings.DefaultDays
	}
	f := repository.JobFilter{
		Text: strings.TrimSpace(req.Text), Kinds: listOf(req.Kinds), Cities: listOf(req.Cities), WorkModes: listOf(req.WorkModes),
		CompanyId: req.CompanyId, IndiaOnly: !req.Abroad, PostedFrom: now.Add(-time.Duration(days) * hoursPerDay * time.Hour),
		SeenFrom: now.Add(-time.Duration(s.settings.SeenDays) * hoursPerDay * time.Hour),
	}
	if req.Skill != "" {
		f.Skill = skills.Default().Normalize(req.Skill)
	}
	if req.Saved { // a saved job stays listed however old it is, for as long as it is open
		f.SavedBy, f.PostedFrom, f.SeenFrom, f.IndiaOnly = userId, time.Time{}, time.Time{}, false
	}
	if req.Followed {
		f.FollowedBy = userId
	}
	setBand := func(b experiencebandenum.ExperienceBand) {
		_, top := b.Years()
		f.MaxYears = &top
		for _, l := range b.Levels(true) {
			f.Levels = append(f.Levels, string(l))
		}
	}
	if req.Band != "" {
		setBand(experiencebandenum.ExperienceBand(req.Band))
	}

	if req.Mine {
		searches, err := s.repo.SearchProfileRepository.GetAllByUserId(ctx, userId, nil)
		if err != nil {
			return f, err
		}
		if i := slices.IndexFunc(searches, func(p entity.SearchProfile) bool { return p.IsEnabled }); i >= 0 {
			applySearch(&f, searches[i], req, setBand)
		}
	}
	f.Software = slices.ContainsFunc(f.Kinds, func(k string) bool { return slices.Contains(softwareKinds, k) })

	return f, nil
}

func applySearch(
	f *repository.JobFilter, p entity.SearchProfile, req ListRequest, setBand func(experiencebandenum.ExperienceBand),
) {
	if len(f.Kinds) == 0 {
		f.Kinds = p.JobCategories
	}
	if req.Band == "" {
		if p.ExperienceBand != nil {
			setBand(*p.ExperienceBand)
		} else {
			top := p.ExperienceMaxYears
			f.MaxYears = &top
			for _, b := range experiencebandenum.Ordered {
				if lo, hi := b.Years(); lo < p.ExperienceMaxYears && hi > p.ExperienceMinYears {
					for _, l := range b.Levels(true) {
						f.Levels = append(f.Levels, string(l))
					}
				}
			}
		}
	}
	if len(f.Cities) > 0 {
		return
	}
	for _, token := range p.Places {
		w, ok := place.ParseWanted(token)
		if !ok {
			continue
		}
		if w.Kind != place.WantCity { // all of India, or remote: no single city to filter by
			f.Cities = nil
			return
		}
		f.Cities = append(f.Cities, w.Value)
	}
}

func listOf(raw string) []string {
	out := []string{}
	for _, v := range strings.Split(raw, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}

	return out
}

// cards fills in one page of jobs: their rows, companies, and whether the user saved or matched them.
func (s *discoverService) cards(ctx context.Context, userId string, rows []scored) ([]JobCard, httperror.AppError) {
	ids, companyIds := make([]string, 0, len(rows)), []string{}
	for _, r := range rows {
		ids, companyIds = append(ids, r.Id), append(companyIds, r.CompanyId)
	}
	if len(ids) == 0 {
		return []JobCard{}, nil
	}
	jobs, err := s.repo.JobRepository.GetByIds(ctx, ids, nil)
	if err != nil {
		return nil, err
	}
	companies, err := s.repo.CompanyRepository.GetByIds(ctx, companyIds, nil)
	if err != nil {
		return nil, err
	}
	saved, err := s.repo.SavedJobRepository.Among(ctx, userId, ids, nil)
	if err != nil {
		return nil, err
	}
	matches, err := s.repo.UserJobMatchRepository.GetByUserJobs(ctx, userId, ids, nil)
	if err != nil {
		return nil, err
	}

	opened, err := s.plans.Opened(ctx, userId, featureenum.JOB_VIEWS, ids)
	if err != nil {
		return nil, err
	}

	jobById, nameById := map[string]entity.Job{}, map[string]string{}
	for _, j := range jobs {
		jobById[j.ID] = j
	}
	for _, c := range companies {
		nameById[c.ID] = c.Name
	}

	out := make([]JobCard, 0, len(rows))
	for _, r := range rows {
		j, ok := jobById[r.Id]
		if !ok {
			continue
		}
		if !opened.Has(j.ID) {
			out = append(out, lockedCard(j, r.score))
			continue
		}
		out = append(out, card(j, nameById[j.CompanyId], r.score, saved[j.ID], matches[j.ID]))
	}

	return out, nil
}

// lockedCard is all that is sent of a job that isn't opened: nothing that names the company or the posting.
func lockedCard(j entity.Job, sc score) JobCard {
	return JobCard{
		Id: j.ID, Locked: true, Kind: plan.KindOf(j.Kinds, j.Software), Cities: plan.CityLabels(j.Cities), WorkMode: j.WorkMode,
		Fit: sc.total, FitLabel: label(sc.total), PostedAt: postedAt(j), Locations: []string{}, Have: []string{}, Missing: []string{},
	}
}

func postedAt(j entity.Job) time.Time {
	if j.PostedAt != nil {
		return *j.PostedAt
	}

	return j.FirstSeenAt
}

func card(j entity.Job, companyName string, sc score, saved bool, m entity.UserJobMatch) JobCard {
	locations := []string(j.Locations)
	if locations == nil {
		locations = []string{}
	}

	return JobCard{
		Id: j.ID, Title: j.Title, Company: companyName, CompanyId: j.CompanyId, Locations: locations, WorkMode: j.WorkMode,
		ExpMin: j.ExpMin, ExpMax: j.ExpMax, SalaryMin: j.SalaryMin, SalaryMax: j.SalaryMax, Currency: j.SalaryCurrency,
		Period: j.SalaryPeriod, PostedAt: postedAt(j), ApplyURL: j.ApplyURL, ATS: j.ATS, Fit: sc.total, FitLabel: label(sc.total),
		Have: sc.have, Missing: sc.missing, Cities: []string{}, Saved: saved, MatchId: m.ID, MatchStatus: string(m.Status),
	}
}

// jobBrief is a stored job as scoring sees it.
func (s *discoverService) jobBrief(ctx context.Context, j entity.Job) repository.JobBrief {
	if !j.FactsRead {
		j.JobFacts = company.ReadFacts(j)
	}
	b := repository.JobBrief{
		Id: j.ID, CompanyId: j.CompanyId, Title: j.Title, Kinds: j.Kinds, Software: j.Software, Level: j.Level,
		ExpMin: j.ExpMin, ExpMax: j.ExpMax, Skills: j.Skills,
	}
	if a, err := s.repo.JDAnalysisRepository.GetByHash(ctx, j.JdHash, nil); err == nil && a != nil {
		b.MustSkills = a.MustHaveSkills
	}

	return b
}

func (s *discoverService) job(ctx context.Context, jobId string) (*entity.Job, string, httperror.AppError) {
	j, err := s.repo.JobRepository.GetById(ctx, jobId, nil)
	if err != nil {
		return nil, "", err
	}
	if j == nil {
		return nil, "", httperror.NewHTTPError(httperror.NOT_FOUND, MsgJobNotFound)
	}
	c, err := s.repo.CompanyRepository.GetById(ctx, j.CompanyId, nil)
	if err != nil {
		return nil, "", err
	}
	name := ""
	if c != nil {
		name = c.Name
	}

	return j, name, nil
}

func (s *discoverService) Get(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError) {
	j, companyName, err := s.job(ctx, jobId)
	if err != nil {
		return DetailResponse{}, err
	}
	p, _, ready, err := s.person(ctx, userId)
	if err != nil {
		return DetailResponse{}, err
	}
	opened, err := s.plans.Opened(ctx, userId, featureenum.JOB_VIEWS, []string{jobId})
	if err != nil {
		return DetailResponse{}, err
	}
	if !opened.Has(jobId) {
		return s.lockedDetail(ctx, *j, p, ready), nil
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
		return DetailResponse{}, err
	}
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return DetailResponse{}, err
	}
	saved, err := s.repo.SavedJobRepository.Among(ctx, userId, []string{jobId}, nil)
	if err != nil {
		return DetailResponse{}, err
	}
	matches, err := s.repo.UserJobMatchRepository.GetByUserJobs(ctx, userId, []string{jobId}, nil)
	if err != nil {
		return DetailResponse{}, err
	}

	sc, checks := score{have: []string{}, missing: []string{}}, []Check{}
	resp := DetailResponse{People: []PeopleLink{}}
	if access.Has(featureenum.REFERRALS) {
		resp.People = s.peopleLinks(ctx, userId, *j, companyName)
	}
	if ready {
		b := s.jobBrief(ctx, *j)
		sc = p.score(b)
		checks = p.checks(b, sc)
		if r, err := s.repo.FitReviewRepository.Get(ctx, userId, jobId, p.versionId, nil); err == nil && r != nil {
			resp.Review = &Review{Score: r.Score, Verdict: r.Verdict, Reasons: nonNil(r.Reasons), Gaps: nonNil(r.Gaps)}
			sc = sc.withReview(r.Score, s.settings.FitWeight)
		}
		resp.CanReview = resp.Review == nil && s.ai.HasLLM() && access.Has(featureenum.JOB_REVIEW)
	}
	left, err := s.plans.Left(ctx, userId, featureenum.MESSAGES, jobId)
	if err != nil {
		return DetailResponse{}, err
	}

	ask, err := s.repo.ReferralRepository.Get(ctx, userId, jobId, nil)
	if err != nil {
		return DetailResponse{}, err
	}
	if ask != nil {
		r := s.referral(ask)
		resp.Referral = &r
	}

	resp.JobCard = card(*j, companyName, sc, saved[jobId], matches[jobId])
	resp.JdText, resp.Checks, resp.Open = j.JdText, checks, j.Status == jobstatusenum.OPEN
	resp.BotCanFill, resp.ResumeName = s.handlers.HasHandler(j.ATS), p.name
	resp.DraftsLeft, resp.DraftTries = left.Credits, left.Tries
	resp.ContactName = s.resumes.Contact(ctx, userId).Name

	return resp, nil
}

func (s *discoverService) lockedDetail(ctx context.Context, j entity.Job, p person, ready bool) DetailResponse {
	sc := score{}
	if ready {
		sc = p.score(s.jobBrief(ctx, j))
	}

	return DetailResponse{
		JobCard: lockedCard(j, sc), Checks: []Check{}, People: []PeopleLink{}, Open: j.Status == jobstatusenum.OPEN, ResumeName: p.name,
	}
}

// Open spends one of the plan's job views on a locked job and returns it in full.
func (s *discoverService) Open(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError) {
	if _, _, err := s.job(ctx, jobId); err != nil {
		return DetailResponse{}, err
	}
	opened, err := s.plans.Opened(ctx, userId, featureenum.JOB_VIEWS, []string{jobId})
	if err != nil {
		return DetailResponse{}, err
	}
	if !opened.Has(jobId) { // opening its match opened it too
		if err := s.plans.Take(ctx, userId, featureenum.JOB_VIEWS, jobId, nil); err != nil {
			return DetailResponse{}, err
		}
	}

	return s.Get(ctx, userId, jobId)
}

// checks explains the score part by part.
func (p person) checks(b repository.JobBrief, sc score) []Check {
	title := "A kind of work your resume is for"
	switch {
	case sc.title == unknownPart:
		title = "The title doesn't say what kind of work it is"
	case sc.title == 0:
		title = "A different kind of work from your resume"
	case sc.title < anySoftware:
		title = "Close to the work your resume is for"
	}

	skillNote, shown := "The posting names no skills we know", sc.skills
	if n := len(sc.have) + len(sc.missing); n > 0 {
		shown = float64(len(sc.have)) / float64(n)
		skillNote = fmt.Sprintf("Your resume shows %d of its %d main skills", len(sc.have), n)
	}

	asks := ""
	switch {
	case b.ExpMin != nil && b.ExpMax != nil:
		asks = fmt.Sprintf("Asks for %d–%d years", *b.ExpMin, *b.ExpMax)
	case b.ExpMin != nil:
		asks = fmt.Sprintf("Asks for %d+ years", *b.ExpMin)
	default:
		asks = "States no years of experience"
	}
	if p.years != nil {
		asks += fmt.Sprintf("; your resume shows about %s", yearsText(*p.years))
	}

	pct := func(v float64) int { return int(math.Round(v * percent)) }

	return []Check{
		{Key: "TITLE", Score: pct(sc.title), Note: title},
		{Key: "SKILLS", Score: pct(shown), Note: skillNote},
		{Key: "EXPERIENCE", Score: pct(sc.experience), Note: asks},
	}
}

func yearsText(y float64) string {
	switch {
	case y < 1:
		return "under a year"
	case y < 2: //nolint:mnd // singular
		return "1 year"
	default:
		return fmt.Sprintf("%d years", int(y))
	}
}

func (s *discoverService) Save(ctx context.Context, userId string, jobId string, saved bool) httperror.AppError {
	if _, _, err := s.job(ctx, jobId); err != nil {
		return err
	}
	if saved {
		if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
			return err
		}
	}

	return s.repo.SavedJobRepository.Set(ctx, userId, jobId, saved, nil)
}

// Pick puts a job into the user's matches, waiting for review, whatever their search says about it. A match they had
// for it comes back to review if it had ended without an application.
func (s *discoverService) Pick(ctx context.Context, userId string, jobId string) (PickResponse, httperror.AppError) {
	j, _, err := s.job(ctx, jobId)
	if err != nil {
		return PickResponse{}, err
	}
	if j.Status != jobstatusenum.OPEN {
		return PickResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgJobClosed)
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
		return PickResponse{}, err
	}
	p, _, ready, err := s.person(ctx, userId)
	if err != nil {
		return PickResponse{}, err
	}
	if !ready {
		return PickResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNeedResume)
	}
	sc := p.score(s.jobBrief(ctx, *j))

	matchId, oldFile := "", ""
	err = s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.repo.UserRepository.LockById(ctx, userId, tx); err != nil { // two clicks make one match
			return err
		}
		prior, err := s.repo.UserJobMatchRepository.GetByUserJob(ctx, userId, jobId, tx)
		if err != nil {
			return err
		}
		m := entity.UserJobMatch{UserId: userId, JobId: jobId, CtcSource: ctcsourceenum.UNKNOWN, Tier: unlistedTier}
		if prior != nil {
			m = *prior
			if !slices.Contains(matchstatusenum.Unsent, m.Status) {
				matchId = m.ID
				return nil
			}
		}
		// the same job posted twice is one application
		twin, err := s.repo.UserJobMatchRepository.SentOrActive(ctx, userId, j.DedupHash, tx)
		if err != nil {
			return err
		}
		if twin != nil {
			matchId = twin.ID
			return nil
		}
		// a job put into the matches is one of the matches the plan opens
		if err := s.plans.Take(ctx, userId, featureenum.MATCH_VIEWS, jobId, tx); err != nil {
			return err
		}
		if prior != nil {
			if m.TailoredKey != nil {
				oldFile = *m.TailoredKey
			}
			if err := s.repo.UserJobMatchRepository.ClearTailored(ctx, userId, m.ID, tx); err != nil {
				return err
			}
		}
		reason := p.name + ": the resume in use when you added this job"
		m.CompanyId, m.DedupHash, m.JobPostedAt = j.CompanyId, j.DedupHash, j.PostedAt
		m.ResumeId, m.ResumeVersionId, m.ResumePick, m.ResumeReason = p.resumeId, p.versionId, resumepickenum.SCORE, &reason
		m.Score, m.MissingSkills = float64(sc.total), sc.missing
		m.ScoreBreakdown = nil // the quick score has its own parts, shown on the job's page
		m.Reason, m.StatusReason = "Added by you from Find jobs", nil
		m.Status, m.Picked = matchstatusenum.REVIEW, true
		saved, err := s.repo.UserJobMatchRepository.Save(ctx, m, tx)
		if err != nil {
			return err
		}
		matchId = saved.ID

		// tailoring leads with what the AI reads the job as asking for
		return s.jobQueue.Enqueue(ctx, queue.AnalyzeJobArgs{JobId: jobId}, &river.InsertOpts{
			Queue: queue.QueueLLM, Priority: queue.PriorityUser, MaxAttempts: 3, //nolint:mnd // a few tries
		}, tx)
	})

	if err == nil && oldFile != "" {
		if delErr := s.files.Delete(ctx, oldFile); delErr != nil {
			logger.GetLogger().WarnCtx(ctx, "deleting an old tailored resume failed: %v", delErr)
		}
	}

	return PickResponse{MatchId: matchId}, err
}

// Review has the AI read the resume in use against the job (one of the plan's AI reviews).
func (s *discoverService) Review(ctx context.Context, userId string, jobId string) (DetailResponse, httperror.AppError) {
	p, _, ready, err := s.person(ctx, userId)
	if err != nil {
		return DetailResponse{}, err
	}
	if !ready {
		return DetailResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNeedResume)
	}
	if err := s.plans.Need(ctx, userId, featureenum.JOB_REVIEW); err != nil {
		return DetailResponse{}, err
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
		return DetailResponse{}, err
	}
	args := queue.FitReviewArgs{UserId: userId, JobId: jobId, ResumeVersionId: p.versionId}
	if reviewErr := s.reviewer.ReviewFit(ctx, args); reviewErr != nil {
		logger.GetLogger().WarnCtx(ctx, "reviewing job %s for user %s failed: %v", jobId, userId, reviewErr)
		return DetailResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	resp, err := s.Get(ctx, userId, jobId)
	if err == nil && resp.Review == nil && resp.Open && s.ai.HasLLM() { // ReviewFit does nothing once the plan's are used
		access, err := s.plans.Access(ctx, userId)
		if err != nil {
			return DetailResponse{}, err
		}
		return DetailResponse{}, httperror.NewHTTPError(httperror.PAYMENT_REQUIRED, access.UsedUpText(featureenum.AI_REVIEWS))
	}

	return resp, err
}

// Check scores a job from elsewhere: a link we have the job for, or the pasted description. Nothing is stored.
func (s *discoverService) Check(ctx context.Context, userId string, req CheckRequest) (CheckResponse, httperror.AppError) {
	p, _, ready, err := s.person(ctx, userId)
	if err != nil {
		return CheckResponse{}, err
	}
	if !ready {
		return CheckResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNeedResume)
	}
	if req.URL != "" {
		id, err := s.repo.JobRepository.FindOpenByURL(ctx, req.URL, nil)
		if err != nil {
			return CheckResponse{}, err
		}
		if id != "" {
			return CheckResponse{JobId: id, Checks: []Check{}, Have: []string{}, Missing: []string{}}, nil
		}
		if strings.TrimSpace(req.Text) == "" {
			return CheckResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgPasteText)
		}
	}

	text := strings.TrimSpace(req.Text)
	if r := []rune(text); len(r) > s.settings.MaxTextChars {
		text = string(r[:s.settings.MaxTextChars])
	}
	if len(strings.Fields(text)) < minCheckedWords {
		return CheckResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgTextTooShort)
	}
	if err := s.plans.Take(ctx, userId, featureenum.JOB_CHECKS, entity.NewID(), nil); err != nil {
		return CheckResponse{}, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" { // people paste the title first
		title, _, _ = strings.Cut(text, "\n")
	}
	j := entity.Job{Title: title, JdText: text, ExperienceText: company.ExperienceIn(text)}
	j.JobFacts = company.ReadFacts(j)
	b := repository.JobBrief{
		Title: title, Kinds: j.Kinds, Software: j.Software, Level: j.Level, ExpMin: j.ExpMin, ExpMax: j.ExpMax, Skills: j.Skills,
	}
	sc := p.score(b)

	return CheckResponse{
		Fit: sc.total, FitLabel: label(sc.total), Checks: p.checks(b, sc), Have: sc.have, Missing: sc.missing, ResumeName: p.name,
	}, nil
}

// peopleLinks are searches for someone to ask: the user opens them signed in as themselves.
func (s *discoverService) peopleLinks(ctx context.Context, userId string, j entity.Job, companyName string) []PeopleLink {
	if companyName == "" {
		return []PeopleLink{}
	}
	link := func(label, why, words string) PeopleLink {
		q := url.Values{"keywords": {words}, "origin": {"GLOBAL_SEARCH_HEADER"}}
		return PeopleLink{Label: label, Why: why, URL: "https://www.linkedin.com/search/results/people/?" + q.Encode()}
	}

	out := []PeopleLink{}
	if p, err := s.repo.ProfileRepository.GetByUserId(ctx, userId, nil); err == nil && p != nil {
		if p.College != nil && strings.TrimSpace(*p.College) != "" {
			college := strings.TrimSpace(*p.College)
			out = append(out, link("From your college", "Alumni of "+college+" at "+companyName+" are the likeliest to say yes",
				companyName+" "+college))
		}
		if p.CurrentCompany != nil && strings.TrimSpace(*p.CurrentCompany) != "" {
			current := strings.TrimSpace(*p.CurrentCompany)
			out = append(out, link("Worked where you work", "People at "+companyName+" who were at "+current, companyName+" "+current))
		}
	}

	return append(
		out,
		link("On the team", "People doing this kind of work can refer you and tell you about the team", companyName+" "+teamWords(j.Title)),
		link("Recruiters", "They own the opening; ask about the role rather than for a referral", companyName+" recruiter talent acquisition"),
	)
}

// teamWords is the title without its level and extras, as people write their own title.
func teamWords(title string) string {
	title, _, _ = strings.Cut(title, ",")
	title, _, _ = strings.Cut(title, " - ")
	title, _, _ = strings.Cut(title, "(")
	keep := []string{}
	for _, w := range strings.Fields(title) {
		switch w = strings.Trim(w, ".,|-/:"); strings.ToLower(w) {
		case "", "i", "ii", "iii", "1", "2", "3", "associate", "junior", "senior", "sr", "jr", "intern", "trainee", "graduate":
		default:
			keep = append(keep, w)
		}
	}

	return strings.Join(keep, " ")
}

// writing is what a text about a job is written from.
type writing struct {
	job     *entity.Job
	company string
	text    string // the resume's
	doc     resumedoc.Doc
	known   []string // skills the user confirmed
	avoid   []string // asked for, not on the resume
	years   float64
	contact resumedoc.Contact
}

// writing reads the job and the resume a text is written from; refused for a job that isn't opened.
func (s *discoverService) writing(ctx context.Context, userId string, jobId string) (writing, httperror.AppError) {
	j, companyName, err := s.job(ctx, jobId)
	if err != nil {
		return writing{}, err
	}
	p, version, ready, err := s.person(ctx, userId)
	if err != nil {
		return writing{}, err
	}
	if !ready {
		return writing{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNeedResume)
	}
	if version.Structured.Val == nil || version.ExtractedText == nil {
		return writing{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNotRead)
	}
	if !s.ai.HasLLM() {
		return writing{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
		return writing{}, err
	}
	w := writing{
		job: j, company: companyName, text: *version.ExtractedText, doc: version.Structured.Val.Doc, known: []string{},
		avoid: p.score(s.jobBrief(ctx, *j)).missing, years: valueOf(version.FocusExperienceYears), contact: s.resumes.Contact(ctx, userId),
	}
	if r, err := s.repo.ResumeRepository.GetById(ctx, userId, version.ResumeId, nil); err == nil && r != nil {
		w.known = r.Skills
	}

	return w, nil
}

var errNothingLeft = errors.New("the fact check left nothing")

// write has the AI write a text and takes out the sentences that claim something the resume doesn't say.
func (s *discoverService) write(ctx context.Context, w writing, kind string) (string, []string, error) {
	draft, provider, err := s.ai.WriteDraft(ctx, llm.DraftRequest{
		Kind: kind, Doc: w.doc, JobTitle: w.job.Title, Company: w.company, JD: w.job.JdText, Avoid: w.avoid,
	})
	if err != nil {
		return "", nil, err
	}
	body, removed := resumedoc.CheckText(w.doc, w.text, draft.Body, w.known, resumedoc.About{
		Title: w.job.Title, Company: w.company, Years: w.years,
	})
	if strings.TrimSpace(body) == "" {
		return "", nil, errNothingLeft
	}
	logger.GetLogger().InfoCtx(ctx, "drafted %s for job %s with %s: %d sentences taken out", kind, w.job.ID, provider, len(removed))

	return body, removed, nil
}

// Draft writes a cover letter or an answer about the job from the resume. Nothing is sent or stored.
func (s *discoverService) Draft(ctx context.Context, userId string, jobId string, req DraftRequest) (DraftResponse, httperror.AppError) {
	w, err := s.writing(ctx, userId, jobId)
	if err != nil {
		return DraftResponse{}, err
	}
	if err := s.plans.Take(ctx, userId, featureenum.MESSAGES, jobId, nil); err != nil {
		return DraftResponse{}, err
	}
	body, removed, aiErr := s.write(ctx, w, req.Kind)
	if aiErr != nil {
		logger.GetLogger().WarnCtx(ctx, "drafting %s for job %s failed: %v", req.Kind, jobId, aiErr)
		s.plans.GiveBack(ctx, userId, featureenum.MESSAGES, jobId)
		return DraftResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}
	left, err := s.plans.Left(ctx, userId, featureenum.MESSAGES, jobId)
	if err != nil {
		return DraftResponse{}, err
	}

	resp := DraftResponse{Body: body, Removed: removed, DraftsLeft: left.Credits, DraftTries: left.Tries}
	if req.Kind == llm.DraftCoverLetter { // the greeting and sign-off need no AI and must have the right names
		resp.Subject = strings.TrimSuffix(fmt.Sprintf("%s: %s", w.job.Title, w.contact.Name), ": ")
		resp.Body = "Dear " + w.company + " hiring team,\n\n" + body + signed(w.contact, true)
	}

	return resp, nil
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}

	return list
}

func valueOf(n *float64) float64 {
	if n == nil {
		return 0
	}

	return *n
}

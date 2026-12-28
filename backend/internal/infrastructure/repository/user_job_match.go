package repository

import (
	"context"
	"errors"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type MatchFilter struct {
	UserId          string
	Statuses        []matchstatusenum.MatchStatus
	SearchProfileId string
	MinScore        float64
	Newest          bool // newest posting first instead of best first
	MatchId         string
	Limit           int
	Offset          int
}

// MatchRow is a match joined with its job and company for listing.
type MatchRow struct {
	entity.UserJobMatch
	JobTitle     string
	CompanyName  string
	ApplyURL     string
	JobLocations string
	JobWorkMode  *string
	JobKinds     pq.StringArray `gorm:"type:text[]"`
	JobSoftware  bool
	JobCities    pq.StringArray `gorm:"type:text[]"`
	ResumeName   string
	VersionNo    int
}

type UserJobMatchRepository interface {
	Save(ctx context.Context, match entity.UserJobMatch, db *gorm.DB) (entity.UserJobMatch, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.UserJobMatch, httperror.AppError)
	GetByUserJob(ctx context.Context, userId string, jobId string, db *gorm.DB) (*entity.UserJobMatch, httperror.AppError)
	// SentOrActive returns the user's match for another posting of the same job, unless it ended with nothing sent
	SentOrActive(ctx context.Context, userId string, dedupHash string, db *gorm.DB) (*entity.UserJobMatch, httperror.AppError)
	// PickedWaiting lists the jobs the user picked that still wait (review or queue) without an approved tailored file
	PickedWaiting(ctx context.Context, userId string, db *gorm.DB) ([]entity.UserJobMatch, httperror.AppError)
	UserIdsWaitingAt(ctx context.Context, companyId string, db *gorm.DB) ([]string, httperror.AppError)
	GetByUserJobs(ctx context.Context, userId string, jobIds []string, db *gorm.DB) (map[string]entity.UserJobMatch, httperror.AppError)
	GetDedupHashes(ctx context.Context, userId string, excludeJobIds []string, db *gorm.DB) (map[string]bool, httperror.AppError)
	CountAppliedByCompany(ctx context.Context, userId string, since time.Time, db *gorm.DB) (map[string]int, httperror.AppError)
	List(ctx context.Context, filter MatchFilter, db *gorm.DB) ([]MatchRow, int64, httperror.AppError)
	// Unreviewed are the best matches waiting for the user that the AI hasn't reviewed and that reach their search's minimum
	Unreviewed(ctx context.Context, userId string, limit int, db *gorm.DB) ([]entity.UserJobMatch, httperror.AppError)
	Delete(ctx context.Context, id string, db *gorm.DB) httperror.AppError
	CancelQueued(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
	ExpireForJobs(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
	CountCreatedSince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (int64, httperror.AppError)
	NextQueued(ctx context.Context, userId string, excludeCompanyIds []string, excludeIds []string, db *gorm.DB) (
		*entity.UserJobMatch, httperror.AppError)
	// Approve queues a match in review as the user's own decision; false when it isn't in review any more
	Approve(ctx context.Context, userId string, id string, reason *string, db *gorm.DB) (bool, httperror.AppError)
	// DeleteExpired deletes up to limit matches of closed jobs that ended before the cutoff without being used: not
	// picked, never attempted, applied to or listed to apply by hand, and without a tailored resume
	DeleteExpired(ctx context.Context, before time.Time, limit int, db *gorm.DB) (int64, httperror.AppError)
	UpdateStatus(ctx context.Context, id string, from []matchstatusenum.MatchStatus, to matchstatusenum.MatchStatus,
		reason *string, db *gorm.DB) (bool, httperror.AppError)
	// SetTailored stores (or with nil clears) the tailored resume of a match waiting for review; with onlyProposed,
	// only over a proposal (not one discarded or being printed meanwhile)
	SetTailored(ctx context.Context, userId string, id string, t *entity.TailoredResume, state *tailorstateenum.TailorState,
		onlyProposed bool, db *gorm.DB) (bool, httperror.AppError)
	// SetTailoredState moves the tailored resume from one state to another (and sets its file), only from `from`
	// and, with onlyQueued, only while the match is still queued
	SetTailoredState(ctx context.Context, userId string, id string, from tailorstateenum.TailorState,
		to tailorstateenum.TailorState, key *string, onlyQueued bool, db *gorm.DB) (bool, httperror.AppError)
	// ClearTailored removes a match's tailored resume, whatever its state (the caller deletes its file)
	ClearTailored(ctx context.Context, userId string, id string, db *gorm.DB) httperror.AppError
	// TailoredToSweep returns matches that ended without using their tailored file, last changed before a time
	TailoredToSweep(ctx context.Context, before time.Time, limit int, db *gorm.DB) ([]entity.UserJobMatch, httperror.AppError)
	QueuedByHand(ctx context.Context, appliable []atsenum.ATS, limit int, db *gorm.DB) ([]entity.UserJobMatch, httperror.AppError)
}

type userJobMatchRepository struct {
	DB *gorm.DB
}

func NewUserJobMatchRepository(db *gorm.DB) UserJobMatchRepository {
	return &userJobMatchRepository{
		DB: db,
	}
}

func (u userJobMatchRepository) Save(
	ctx context.Context, match entity.UserJobMatch, db *gorm.DB,
) (entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	// the tailored resume has its own writers (SetTailored…), so a re-score can't overwrite one made meanwhile
	if err := tx.WithContext(ctx).Omit(tailoredColumns...).Save(&match).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving match for job %s failed: %v", match.JobId, err)
		return entity.UserJobMatch{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving match failed")
	}

	return match, nil
}

func (u userJobMatchRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.UserJobMatch, httperror.AppError) {
	return u.getOne(ctx, db, "id = ? AND user_id = ?", id, userId)
}

func (u userJobMatchRepository) GetByUserJob(
	ctx context.Context, userId string, jobId string, db *gorm.DB,
) (*entity.UserJobMatch, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ? AND job_id = ?", userId, jobId)
}

func (u userJobMatchRepository) SentOrActive(
	ctx context.Context, userId string, dedupHash string, db *gorm.DB,
) (*entity.UserJobMatch, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ? AND dedup_hash = ? AND status NOT IN ?", userId, dedupHash, matchstatusenum.Unsent)
}

func (u userJobMatchRepository) PickedWaiting(
	ctx context.Context, userId string, db *gorm.DB,
) ([]entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var list []entity.UserJobMatch
	err := tx.WithContext(ctx).Where("user_id = ? AND picked", userId).
		Where("status = ? OR status = ? AND tailored_state IS NULL", matchstatusenum.REVIEW, matchstatusenum.QUEUED).Find(&list).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting picked matches of user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting matches failed")
	}

	return list, nil
}

func (u userJobMatchRepository) GetByUserJobs(
	ctx context.Context, userId string, jobIds []string, db *gorm.DB,
) (map[string]entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := map[string]entity.UserJobMatch{}
	if len(jobIds) == 0 {
		return result, nil
	}

	var matches []entity.UserJobMatch
	if err := tx.WithContext(ctx).Where("user_id = ? AND job_id IN ?", userId, jobIds).Find(&matches).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting matches failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting matches failed")
	}

	for _, m := range matches {
		result[m.JobId] = m
	}

	return result, nil
}

// GetDedupHashes returns the dedup keys of jobs already matched for the user (other than excludeJobIds).
func (u userJobMatchRepository) GetDedupHashes(
	ctx context.Context, userId string, excludeJobIds []string, db *gorm.DB,
) (map[string]bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Where("user_id = ?", userId)
	if len(excludeJobIds) > 0 {
		query = query.Where("job_id NOT IN ?", excludeJobIds)
	}

	var hashes []string
	if err := query.Pluck("dedup_hash", &hashes).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting dedup hashes failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting matches failed")
	}

	result := map[string]bool{}
	for _, h := range hashes {
		result[h] = true
	}

	return result, nil
}

// CountAppliedByCompany counts applications (and ones in progress) per company since a time.
func (u userJobMatchRepository) CountAppliedByCompany(
	ctx context.Context, userId string, since time.Time, db *gorm.DB,
) (map[string]int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []struct {
		CompanyId string
		Count     int
	}

	err := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Select("company_id, count(*) AS count").
		Where("user_id = ? AND status IN ? AND updated_at >= ?", userId,
			[]matchstatusenum.MatchStatus{matchstatusenum.APPLYING, matchstatusenum.APPLIED, matchstatusenum.DRY_RUN}, since).
		Group("company_id").Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications per company failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting applications failed")
	}

	result := map[string]int{}
	for _, r := range rows {
		result[r.CompanyId] = r.Count
	}

	return result, nil
}

// List returns matches best-first: tier, then score, then freshest posting.
func (u userJobMatchRepository) List(ctx context.Context, filter MatchFilter, db *gorm.DB) ([]MatchRow, int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Table("user_job_matches m").
		Joins("JOIN jobs j ON j.id = m.job_id").
		Joins("JOIN companies c ON c.id = m.company_id").
		Joins("JOIN resumes r ON r.id = m.resume_id").
		Joins("JOIN resume_versions v ON v.id = m.resume_version_id").
		Where("m.user_id = ? AND m.deleted_at IS NULL", filter.UserId)

	if len(filter.Statuses) > 0 {
		query = query.Where("m.status IN ?", filter.Statuses)
	}
	if filter.SearchProfileId != "" {
		query = query.Where("m.search_profile_id = ?", filter.SearchProfileId)
	}
	if filter.MinScore > 0 {
		query = query.Where("m.score >= ?", filter.MinScore)
	}
	if filter.MatchId != "" {
		query = query.Where("m.id = ?", filter.MatchId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting matches failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing matches failed")
	}

	order := "m.tier asc, m.score desc, m.job_posted_at desc nulls last, m.id"
	if filter.Newest {
		order = "coalesce(m.job_posted_at, m.created_at) desc, m.id"
	}

	var rows []MatchRow
	err := query.Select(`m.*, j.title AS job_title, c.name AS company_name, j.apply_url AS apply_url,
			array_to_string(j.locations, ' | ') AS job_locations, j.work_mode AS job_work_mode,
			j.kinds AS job_kinds, j.software AS job_software, j.cities AS job_cities,
			r.name AS resume_name, v.version_no AS version_no`).
		Order(order).
		Limit(filter.Limit).Offset(filter.Offset).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing matches failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing matches failed")
	}

	return rows, total, nil
}

func (u userJobMatchRepository) Unreviewed(
	ctx context.Context, userId string, limit int, db *gorm.DB,
) ([]entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var list []entity.UserJobMatch
	err := tx.WithContext(ctx).Table("user_job_matches m").Select("m.*").
		Joins("JOIN search_profiles p ON p.id = m.search_profile_id AND p.deleted_at IS NULL").
		Where("m.user_id = ? AND m.status = ? AND m.deleted_at IS NULL AND m.score >= p.min_match_score", userId, matchstatusenum.REVIEW).
		Where(`NOT EXISTS (SELECT 1 FROM fit_reviews f WHERE f.user_id = m.user_id AND f.job_id = m.job_id
			AND f.resume_version_id = m.resume_version_id)`).
		Order("m.score DESC, m.job_posted_at DESC NULLS LAST, m.id").Limit(limit).Find(&list).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting unreviewed matches of user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting matches failed")
	}

	return list, nil
}

func (u userJobMatchRepository) Delete(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Unscoped().Where("id = ?", id).Delete(&entity.UserJobMatch{}).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting match %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting match failed")
	}

	return nil
}

// CancelQueued cancels a user's queued applications (Stop).
func (u userJobMatchRepository) CancelQueued(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).
		Where("user_id = ? AND status = ?", userId, matchstatusenum.QUEUED).
		Update("status", matchstatusenum.CANCELLED)
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "cancelling queue for user %s failed: %v", userId, result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "cancelling queue failed")
	}

	return result.RowsAffected, nil
}

// ExpireForJobs marks not-yet-applied matches of closed jobs EXPIRED.
func (u userJobMatchRepository) ExpireForJobs(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if len(jobIds) == 0 {
		return nil
	}

	err := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).
		Where("job_id IN ? AND status IN ?", jobIds, []matchstatusenum.MatchStatus{matchstatusenum.REVIEW, matchstatusenum.QUEUED}).
		Update("status", matchstatusenum.EXPIRED).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "expiring matches failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "expiring matches failed")
	}

	return nil
}

// CountCreatedSince counts new matches (for the daily summary).
func (u userJobMatchRepository) CountCreatedSince(
	ctx context.Context, userId string, since time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Where("user_id = ? AND created_at >= ?", userId, since).Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting new matches of user %s failed: %v", userId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting matches failed")
	}

	return count, nil
}

// NextQueued returns the next match to apply for: company tier, then score, then freshest posting.
func (u userJobMatchRepository) NextQueued(
	ctx context.Context, userId string, excludeCompanyIds []string, excludeIds []string, db *gorm.DB,
) (*entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	// a match approved with a tailored resume waits until its PDF is printed
	query := tx.WithContext(ctx).Where("user_id = ? AND status = ?", userId, matchstatusenum.QUEUED).
		Where("tailored_state IS DISTINCT FROM ?", tailorstateenum.PRINTING)
	if len(excludeCompanyIds) > 0 {
		query = query.Where("company_id NOT IN ?", excludeCompanyIds)
	}
	if len(excludeIds) > 0 {
		query = query.Where("id NOT IN ?", excludeIds)
	}

	var match entity.UserJobMatch

	err := query.Order("tier asc, score desc, job_posted_at desc nulls last").First(&match).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting next queued match for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting apply queue failed")
	}

	return &match, nil
}

// QueuedByHand returns queued matches, of every user, that the bot won't fill: the job board has no form handler,
// or the company applies by hand (the user's own setting first, then the company's apply mode); with no
// appliable boards (the bot is off), every queued match. Oldest first.
func (u userJobMatchRepository) QueuedByHand(
	ctx context.Context, appliable []atsenum.ATS, limit int, db *gorm.DB,
) ([]entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var matches []entity.UserJobMatch

	query := tx.WithContext(ctx).Table("user_job_matches AS m").Select("m.*").
		Joins("JOIN companies c ON c.id = m.company_id").
		Where("m.status = ? AND m.deleted_at IS NULL", matchstatusenum.QUEUED).
		Where("m.tailored_state IS DISTINCT FROM ?", tailorstateenum.PRINTING)
	if len(appliable) > 0 {
		query = query.
			Joins("LEFT JOIN user_company_prefs p ON p.user_id = m.user_id AND p.company_id = m.company_id AND p.deleted_at IS NULL").
			Where("c.ats NOT IN ? OR COALESCE(p.apply_mode, c.apply_mode) = ?", appliable, companyapplymodeenum.MANUAL)
	}
	err := query.Order("m.created_at ASC").Limit(limit).Find(&matches).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting queued matches to apply by hand failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting apply queue failed")
	}

	return matches, nil
}

func (u userJobMatchRepository) Approve(
	ctx context.Context, userId string, id string, reason *string, db *gorm.DB,
) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userId, matchstatusenum.REVIEW).
		Updates(map[string]interface{}{"status": matchstatusenum.QUEUED, "status_reason": reason, "approved_by_user": true})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "approving match %s failed: %v", id, result.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "approving match failed")
	}

	return result.RowsAffected == 1, nil
}

func (u userJobMatchRepository) DeleteExpired(ctx context.Context, before time.Time, limit int, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	res := tx.WithContext(ctx).Exec(`DELETE FROM user_job_matches WHERE id IN (
		SELECT m.id FROM user_job_matches m
		WHERE m.status = ? AND m.updated_at < ? AND NOT m.picked AND m.tailored_state IS NULL AND m.tailored_key IS NULL
		  AND NOT EXISTS (SELECT 1 FROM applications a WHERE a.job_id = m.job_id AND a.user_id = m.user_id)
		  AND NOT EXISTS (SELECT 1 FROM manual_apply_items i WHERE i.match_id = m.id)
		  AND NOT EXISTS (SELECT 1 FROM apply_attempts t WHERE t.match_id = m.id)
		LIMIT ?)`, matchstatusenum.EXPIRED, before, limit)
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting expired matches failed: %v", res.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting expired matches failed")
	}

	return res.RowsAffected, nil
}

// UpdateStatus moves a match to a new status only from one of the given statuses (race-safe).
func (u userJobMatchRepository) UpdateStatus(
	ctx context.Context, id string, from []matchstatusenum.MatchStatus, to matchstatusenum.MatchStatus, reason *string, db *gorm.DB,
) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Where("id = ? AND status IN ?", id, from).
		Updates(map[string]interface{}{"status": to, "status_reason": reason})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "updating match %s failed: %v", id, result.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "updating match failed")
	}

	return result.RowsAffected == 1, nil
}

func (u userJobMatchRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var match entity.UserJobMatch

	if err := tx.WithContext(ctx).Where(query, args...).First(&match).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting match failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting match failed")
	}

	return &match, nil
}

// UserIdsWaitingAt lists the users with matches at this company still waiting to be applied (review or queued).
func (u userJobMatchRepository) UserIdsWaitingAt(ctx context.Context, companyId string, db *gorm.DB) ([]string, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var ids []string

	err := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Distinct("user_id").
		Where("company_id = ? AND status IN ?", companyId, []matchstatusenum.MatchStatus{matchstatusenum.REVIEW, matchstatusenum.QUEUED}).
		Pluck("user_id", &ids).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting users waiting at company %s failed: %v", companyId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting matches failed")
	}

	return ids, nil
}

var tailoredColumns = []string{"Tailored", "TailoredKey", "TailoredState"}

func (u userJobMatchRepository) SetTailored(
	ctx context.Context, userId string, id string, t *entity.TailoredResume, state *tailorstateenum.TailorState,
	onlyProposed bool, db *gorm.DB,
) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userId, matchstatusenum.REVIEW)
	if onlyProposed {
		query = query.Where("tailored_state = ?", tailorstateenum.PROPOSED)
	}
	res := query.
		Updates(map[string]any{
			"tailored": entity.JSON[entity.TailoredResume]{Val: t}, "tailored_state": state, "tailored_key": nil,
			"updated_at": time.Now(),
		})
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "storing the tailored resume of match %s failed: %v", id, res.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving match failed")
	}

	return res.RowsAffected == 1, nil
}

func (u userJobMatchRepository) SetTailoredState(
	ctx context.Context, userId string, id string, from tailorstateenum.TailorState, to tailorstateenum.TailorState,
	key *string, onlyQueued bool, db *gorm.DB,
) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	fields := map[string]any{"tailored_state": to, "updated_at": time.Now()}
	if key != nil {
		fields["tailored_key"] = *key
	}
	query := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Where("id = ? AND user_id = ? AND tailored_state = ?", id, userId, from)
	if onlyQueued {
		query = query.Where("status = ?", matchstatusenum.QUEUED)
	}
	res := query.Updates(fields)
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "moving the tailored resume of match %s to %s failed: %v", id, to, res.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving match failed")
	}

	return res.RowsAffected == 1, nil
}

func (u userJobMatchRepository) ClearTailored(ctx context.Context, userId string, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Model(&entity.UserJobMatch{}).Where("id = ? AND user_id = ?", id, userId).
		Updates(map[string]any{"tailored": nil, "tailored_key": nil, "tailored_state": nil, "updated_at": time.Now()}).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing the tailored resume of match %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving match failed")
	}

	return nil
}

func (u userJobMatchRepository) TailoredToSweep(
	ctx context.Context, before time.Time, limit int, db *gorm.DB,
) ([]entity.UserJobMatch, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var matches []entity.UserJobMatch
	err := tx.WithContext(ctx).Where("tailored_key IS NOT NULL AND updated_at < ? AND status IN ?", before,
		[]matchstatusenum.MatchStatus{matchstatusenum.REJECTED, matchstatusenum.CANCELLED, matchstatusenum.EXPIRED}).
		Limit(limit).Find(&matches).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing tailored resumes to sweep failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing matches failed")
	}

	return matches, nil
}

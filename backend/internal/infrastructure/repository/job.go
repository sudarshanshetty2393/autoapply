package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const jobInsertBatch = 200

type JobRepository interface {
	Save(ctx context.Context, job entity.Job, db *gorm.DB) (entity.Job, httperror.AppError)
	CreateMany(ctx context.Context, jobs []entity.Job, db *gorm.DB) httperror.AppError
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Job, httperror.AppError)
	GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.Job, httperror.AppError)
	GetAllByCompanyId(ctx context.Context, companyId string, db *gorm.DB) ([]entity.Job, httperror.AppError)
	GetOpenByCompanyId(ctx context.Context, companyId string, limit int, db *gorm.DB) ([]entity.Job, httperror.AppError)
	GetOpenIds(ctx context.Context, postedAfter time.Time, db *gorm.DB) ([]string, httperror.AppError)
	// GetWithoutFacts returns open jobs whose facts haven't been read; SaveFacts stores the facts of these jobs
	GetWithoutFacts(ctx context.Context, limit int, db *gorm.DB) ([]entity.Job, httperror.AppError)
	SaveFacts(ctx context.Context, jobs []entity.Job, db *gorm.DB) httperror.AppError
	// Public lists what the public job pages show, newest first, with at most this many skills each
	Public(ctx context.Context, seenFrom time.Time, skills int, db *gorm.DB) ([]PublicJob, httperror.AppError)
	// Discover returns the jobs a Find jobs search covers, with only what scoring needs
	Discover(ctx context.Context, f JobFilter, db *gorm.DB) ([]JobBrief, httperror.AppError)
	// FindOpenByURL returns the open job a posting's link belongs to, "" when we don't have it
	FindOpenByURL(ctx context.Context, rawURL string, db *gorm.DB) (string, httperror.AppError)
	TouchSeen(ctx context.Context, ids []string, now time.Time, db *gorm.DB) httperror.AppError
	CloseByIds(ctx context.Context, ids []string, now time.Time, db *gorm.DB) httperror.AppError
	CountOpenByCompanyId(ctx context.Context, companyId string, db *gorm.DB) (int64, httperror.AppError)
	DeleteClosedUnused(ctx context.Context, closedBefore time.Time, limit int, db *gorm.DB) (int64, httperror.AppError)
	// TrimTexts strips the filler from up to limit job texts stored before it was stripped at crawl time
	TrimTexts(ctx context.Context, limit int, strip func(string) string, db *gorm.DB) (int, httperror.AppError)
}

type jobRepository struct {
	DB *gorm.DB
}

func NewJobRepository(db *gorm.DB) JobRepository {
	return &jobRepository{
		DB: db,
	}
}

func (u jobRepository) Save(ctx context.Context, job entity.Job, db *gorm.DB) (entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&job).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving job %s failed: %v", job.ExternalId, err)
		return entity.Job{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving job failed")
	}

	return job, nil
}

// CreateMany inserts new jobs in batches (a first crawl can bring hundreds).
func (u jobRepository) CreateMany(ctx context.Context, jobs []entity.Job, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if len(jobs) == 0 {
		return nil
	}

	if err := tx.WithContext(ctx).CreateInBatches(&jobs, jobInsertBatch).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "inserting %d jobs failed: %v", len(jobs), err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving jobs failed")
	}

	return nil
}

func (u jobRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var job entity.Job

	if err := tx.WithContext(ctx).Where("id = ?", id).First(&job).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting job %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting job failed")
	}

	return &job, nil
}

func (u jobRepository) GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var jobs []entity.Job
	if len(ids) == 0 {
		return jobs, nil
	}

	if err := tx.WithContext(ctx).Where("id IN ?", ids).Find(&jobs).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting jobs failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jobs failed")
	}

	return jobs, nil
}

// GetAllByCompanyId returns every job of a company without JD text (for crawl diffing).
func (u jobRepository) GetAllByCompanyId(ctx context.Context, companyId string, db *gorm.DB) ([]entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var jobs []entity.Job

	err := tx.WithContext(ctx).Select("id", "external_id", "jd_hash", "status", "title", "first_seen_at", "last_seen_at").
		Where("company_id = ?", companyId).Find(&jobs).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting jobs of company %s failed: %v", companyId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jobs failed")
	}

	return jobs, nil
}

func (u jobRepository) GetOpenByCompanyId(
	ctx context.Context, companyId string, limit int, db *gorm.DB,
) ([]entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var jobs []entity.Job

	err := tx.WithContext(ctx).Omit("jd_text").Where("company_id = ? AND status = ?", companyId, jobstatusenum.OPEN).
		Order("posted_at desc nulls last").Limit(limit).Find(&jobs).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting open jobs of company %s failed: %v", companyId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jobs failed")
	}

	return jobs, nil
}

// GetOpenIds lists open jobs posted after the given time (for re-matching a user).
func (u jobRepository) GetOpenIds(ctx context.Context, postedAfter time.Time, db *gorm.DB) ([]string, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var ids []string

	err := tx.WithContext(ctx).Model(&entity.Job{}).
		Where("status = ? AND (posted_at IS NULL OR posted_at >= ?)", jobstatusenum.OPEN, postedAfter).
		Pluck("id", &ids).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting open job ids failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jobs failed")
	}

	return ids, nil
}

func (u jobRepository) TouchSeen(ctx context.Context, ids []string, now time.Time, db *gorm.DB) httperror.AppError {
	return u.updateIds(ctx, db, ids, map[string]interface{}{"last_seen_at": now}, "marking jobs seen")
}

func (u jobRepository) CloseByIds(ctx context.Context, ids []string, now time.Time, db *gorm.DB) httperror.AppError {
	return u.updateIds(ctx, db, ids, map[string]interface{}{"status": jobstatusenum.CLOSED, "closed_at": now}, "closing jobs")
}

func (u jobRepository) CountOpenByCompanyId(ctx context.Context, companyId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.Job{}).Where("company_id = ? AND status = ?", companyId, jobstatusenum.OPEN).Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting open jobs failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting jobs failed")
	}

	return count, nil
}

func (u jobRepository) updateIds(
	ctx context.Context, db *gorm.DB, ids []string, values map[string]interface{}, action string,
) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if len(ids) == 0 {
		return nil
	}

	if err := tx.WithContext(ctx).Model(&entity.Job{}).Where("id IN ?", ids).Updates(values).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", action, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, action+" failed")
	}

	return nil
}

func (u jobRepository) TrimTexts(ctx context.Context, limit int, strip func(string) string, db *gorm.DB) (int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []struct {
		ID     string
		JdText string
	}
	if err := tx.WithContext(ctx).Raw(`SELECT id, jd_text FROM jobs WHERE NOT jd_trimmed LIMIT ?`, limit).Scan(&rows).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading job texts to trim failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "trimming job texts failed")
	}

	for _, r := range rows {
		err := tx.WithContext(ctx).Exec(`UPDATE jobs SET jd_text = ?, jd_trimmed = true WHERE id = ?`, strip(r.JdText), r.ID).Error
		if err != nil {
			logger.GetLogger().ErrorCtx(ctx, "trimming job %s text failed: %v", r.ID, err)
			return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "trimming job texts failed")
		}
	}

	return len(rows), nil
}

// DeleteClosedUnused deletes up to limit jobs closed before the cutoff that no match, application, Apply-by-hand
// item or attempt points to (skip records cascade). It returns how many were deleted.
func (u jobRepository) DeleteClosedUnused(ctx context.Context, closedBefore time.Time, limit int, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	res := tx.WithContext(ctx).Exec(`DELETE FROM jobs WHERE id IN (
		SELECT j.id FROM jobs j
		WHERE j.status = ? AND j.closed_at < ?
		  AND NOT EXISTS (SELECT 1 FROM user_job_matches m WHERE m.job_id = j.id)
		  AND NOT EXISTS (SELECT 1 FROM applications a WHERE a.job_id = j.id)
		  AND NOT EXISTS (SELECT 1 FROM manual_apply_items i WHERE i.job_id = j.id)
		  AND NOT EXISTS (SELECT 1 FROM apply_attempts t WHERE t.job_id = j.id)
		LIMIT ?)`, jobstatusenum.CLOSED, closedBefore, limit)
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting closed jobs failed: %v", res.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting closed jobs failed")
	}

	return res.RowsAffected, nil
}

func (u jobRepository) GetWithoutFacts(ctx context.Context, limit int, db *gorm.DB) ([]entity.Job, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var jobs []entity.Job
	err := tx.WithContext(ctx).Select("id", "title", "locations", "work_mode", "experience_text", "jd_text").
		Where("status = ? AND NOT facts_read", jobstatusenum.OPEN).Limit(limit).Find(&jobs).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting jobs without facts failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jobs failed")
	}

	return jobs, nil
}

func (u jobRepository) SaveFacts(ctx context.Context, jobs []entity.Job, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, j := range jobs {
			err := tx.Exec(`UPDATE jobs SET kinds = ?, software = ?, level = ?, in_india = ?, cities = ?, exp_min = ?, exp_max = ?,
				skills = ?, facts_read = true WHERE id = ?`, j.Kinds, j.Software, j.Level, j.InIndia, j.Cities, j.ExpMin, j.ExpMax,
				j.Skills, j.ID).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving job facts failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving jobs failed")
	}

	return nil
}

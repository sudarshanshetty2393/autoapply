package repository

import (
	"context"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// SkillCount is how many jobs ask for a skill as a must-have.
type SkillCount struct {
	Skill string
	Jobs  int
}

// SkillDemandRepository answers which skills a user's jobs ask for most, for the ATS keyword check.
type SkillDemandRepository interface {
	// ForMatches counts must-have skills over the jobs matched to the user since a time; total is the number of
	// those jobs with a reading. Loose fits (under the search's own score) don't count: their skills are other people's
	ForMatches(ctx context.Context, userId string, since time.Time, limit int, db *gorm.DB) ([]SkillCount, int, httperror.AppError)
	// ForCategories does the same over the newest open jobs of these kinds of work (for users with few matches),
	// looking at no more than sample jobs
	ForCategories(ctx context.Context, categories []string, sample int, limit int, db *gorm.DB) ([]SkillCount, int, httperror.AppError)
}

type skillDemandRepository struct {
	DB *gorm.DB
}

func NewSkillDemandRepository(db *gorm.DB) SkillDemandRepository {
	return &skillDemandRepository{DB: db}
}

func (u skillDemandRepository) ForMatches(
	ctx context.Context, userId string, since time.Time, limit int, db *gorm.DB,
) ([]SkillCount, int, httperror.AppError) {
	return u.count(ctx, db, `
		WITH jobs AS (
			SELECT DISTINCT ON (j.id) a.must_have_skills
			FROM user_job_matches m
			JOIN jobs j ON j.id = m.job_id AND j.deleted_at IS NULL
			JOIN jd_analyses a ON a.jd_hash = j.jd_hash AND a.deleted_at IS NULL
			LEFT JOIN search_profiles p ON p.id = m.search_profile_id
			WHERE m.user_id = ? AND m.created_at > ? AND m.deleted_at IS NULL AND (m.picked OR m.score >= COALESCE(p.min_match_score, 0))
		)`, limit, userId, since)
}

func (u skillDemandRepository) ForCategories(
	ctx context.Context, categories []string, sample int, limit int, db *gorm.DB,
) ([]SkillCount, int, httperror.AppError) {
	if len(categories) == 0 {
		return []SkillCount{}, 0, nil
	}

	return u.count(ctx, db, `
		WITH jobs AS (
			SELECT a.must_have_skills
			FROM jobs j
			JOIN jd_analyses a ON a.jd_hash = j.jd_hash
			WHERE j.status = 'OPEN' AND j.deleted_at IS NULL AND a.deleted_at IS NULL AND a.role_category = ANY(?)
			ORDER BY j.first_seen_at DESC
			LIMIT ?
		)`, limit, pq.StringArray(categories), sample)
}

// count runs the jobs CTE once and counts each skill once per job, most asked first, with the number of jobs.
func (u skillDemandRepository) count(
	ctx context.Context, db *gorm.DB, jobsCTE string, limit int, args ...any,
) ([]SkillCount, int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []struct {
		Skill string
		Jobs  int
		Total int
	}
	err := tx.WithContext(ctx).Raw(jobsCTE+`
		SELECT skill, count(*) AS jobs, (SELECT count(*) FROM jobs) AS total
		FROM jobs, LATERAL (SELECT DISTINCT unnest(must_have_skills) AS skill) s
		GROUP BY skill ORDER BY jobs DESC, skill LIMIT ?`, append(args, limit)...).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading skill demand failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading skill demand failed")
	}

	out := make([]SkillCount, 0, len(rows))
	total := 0
	for _, r := range rows {
		out = append(out, SkillCount{Skill: r.Skill, Jobs: r.Jobs})
		total = r.Total
	}

	return out, total, nil
}

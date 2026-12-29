package repository

import (
	"context"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// PublicJob is what the public job pages count and show of an open job in India.
type PublicJob struct {
	Title     string
	CompanyId string
	Company   string
	WorkMode  string
	Kinds     pq.StringArray `gorm:"type:text[]"`
	Software  bool
	Level     string
	Cities    pq.StringArray `gorm:"type:text[]"`
	ExpMin    *int
	ExpMax    *int
	Skills    pq.StringArray `gorm:"type:text[]"` // most mentioned first
	PostedAt  time.Time
	SeenAt    time.Time // when it came in
}

// Public lists the open jobs in India still on their board since seenFrom, newest first, each with its first skills.
func (u jobRepository) Public(ctx context.Context, seenFrom time.Time, skills int, db *gorm.DB) ([]PublicJob, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var out []PublicJob
	err := tx.WithContext(ctx).Table("jobs j").
		Select(`j.title, j.company_id, c.name AS company, COALESCE(j.work_mode, '') AS work_mode, j.kinds, j.software, j.level, j.cities,
			j.exp_min, j.exp_max, j.skills[1:?] AS skills, COALESCE(j.posted_at, j.first_seen_at) AS posted_at, j.first_seen_at AS seen_at`, skills).
		Joins("JOIN companies c ON c.id = j.company_id AND c.deleted_at IS NULL").
		Where("j.status = ? AND j.deleted_at IS NULL AND j.facts_read AND j.in_india AND j.last_seen_at >= ?", jobstatusenum.OPEN, seenFrom).
		Order("COALESCE(j.posted_at, j.first_seen_at) DESC, j.id").Scan(&out).Error

	return out, failure(ctx, "reading the public jobs", err)
}

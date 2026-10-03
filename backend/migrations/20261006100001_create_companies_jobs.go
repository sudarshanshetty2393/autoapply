package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Company struct {
	ID                  string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt           time.Time      `gorm:"not null"`
	UpdatedAt           time.Time      `gorm:"not null"`
	DeletedAt           gorm.DeletedAt `gorm:"index"`
	Name                string         `gorm:"type:citext;not null"`
	Slug                string         `gorm:"type:varchar(120);not null;uniqueIndex:idx_companies_slug,where:deleted_at IS NULL"`
	CareersURL          string         `gorm:"not null"`
	ATS                 string         `gorm:"column:ats;type:varchar(24);not null;index"`
	BoardToken          *string        `gorm:"type:varchar(120)"`
	CompanyType         *string        `gorm:"type:varchar(16)"`
	IsActive            bool           `gorm:"not null;default:true"`
	CrawlStatus         string         `gorm:"type:varchar(16);not null;default:'NEVER'"`
	LastCheckedAt       *time.Time     `gorm:"index"`
	LastSuccessAt       *time.Time
	LastError           *string
	ConsecutiveFailures int     `gorm:"not null;default:0"`
	OpenJobs            int     `gorm:"not null;default:0"`
	AddedByUserId       *string `gorm:"type:varchar(32)"`
}

type Job struct {
	ID             string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt      time.Time      `gorm:"not null"`
	UpdatedAt      time.Time      `gorm:"not null"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	CompanyId      string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_jobs_company_external"`
	Source         string         `gorm:"type:varchar(24);not null"`
	ExternalId     string         `gorm:"type:varchar(120);not null;uniqueIndex:idx_jobs_company_external"`
	Title          string         `gorm:"not null"`
	Department     *string
	Locations      pq.StringArray `gorm:"type:text[]"`
	WorkMode       *string        `gorm:"type:varchar(16)"`
	ExperienceText *string
	SalaryMin      *float64   `gorm:"type:numeric(14,2)"`
	SalaryMax      *float64   `gorm:"type:numeric(14,2)"`
	SalaryCurrency *string    `gorm:"type:varchar(8)"`
	SalaryPeriod   *string    `gorm:"type:varchar(16)"`
	PostedAt       *time.Time `gorm:"index"`
	JdText         string     `gorm:"not null;default:''"`
	JdHash         string     `gorm:"type:char(64);not null;index"`
	ApplyURL       string     `gorm:"not null"`
	ATS            string     `gorm:"column:ats;type:varchar(24);not null"`
	DedupHash      string     `gorm:"type:char(64);not null;index"`
	Status         string     `gorm:"type:varchar(16);not null;index"`
	FirstSeenAt    time.Time  `gorm:"not null"`
	LastSeenAt     time.Time  `gorm:"not null"`
	ClosedAt       *time.Time
}

func Migration20261006100001_create_companies_jobs() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261006100001_create_companies_jobs",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Company{}, &Job{}); err != nil {
				return err
			}
			return tx.Exec(`ALTER TABLE jobs ADD CONSTRAINT fk_jobs_company
				FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&Job{}, &Company{})
		},
	}
}

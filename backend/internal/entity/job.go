package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
)

// Job is one normalized job posting (requirements §4.2), shared by all users.
type Job struct {
	BaseModel
	CompanyId      string
	Source         atsenum.ATS
	ExternalId     string
	Title          string
	Department     *string
	Locations      pq.StringArray `gorm:"type:text[]"`
	WorkMode       *string
	ExperienceText *string
	SalaryMin      *float64
	SalaryMax      *float64
	SalaryCurrency *string
	SalaryPeriod   *string
	PostedAt       *time.Time
	JdText         string
	JdHash         string
	JdTrimmed      bool // JdText has had its filler stripped (source.StripFiller)
	ApplyURL       string
	ATS            atsenum.ATS `gorm:"column:ats"`
	DedupHash      string
	Status         jobstatusenum.JobStatus
	FirstSeenAt    time.Time
	LastSeenAt     time.Time
	ClosedAt       *time.Time
}

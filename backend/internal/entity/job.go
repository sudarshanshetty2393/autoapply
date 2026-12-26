package entity

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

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
	JobFacts
}

// JobFacts is what the posting itself says (no AI), read once at crawl: Find jobs filters and scores by it.
type JobFacts struct {
	Kinds     pq.StringArray `gorm:"type:text[]"` // job categories the title names
	Software  bool           // a software title that names no kind ("Software Engineer")
	Level     string         // jobtitle.Level
	InIndia   bool           // in India, or remote and open to people in India
	Cities    pq.StringArray `gorm:"type:text[]"` // place city keys
	ExpMin    *int
	ExpMax    *int
	Skills    pq.StringArray `gorm:"type:text[]"` // most mentioned first
	FactsRead bool
}

// BeforeSave keeps the list columns empty rather than NULL when a job's facts haven't been read.
func (j *Job) BeforeSave(_ *gorm.DB) error {
	for _, list := range []*pq.StringArray{&j.Kinds, &j.Cities, &j.Skills} {
		if *list == nil {
			*list = pq.StringArray{}
		}
	}

	return nil
}

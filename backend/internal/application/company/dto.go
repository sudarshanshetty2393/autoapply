package company

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/detectstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings come from CRAWL_* env settings.
type Settings struct {
	Interval          time.Duration
	MaxJobsPerCompany int
	MaxAttempts       int
	DueBatchSize      int
	DetectTimeout     time.Duration
	// PacedATS are boards whose companies share one request pace (Workday): they are crawled every PacedInterval,
	// their start times PacedSpacing apart, so their crawls don't all wait on the same pace at once.
	PacedATS      []atsenum.ATS
	PacedInterval time.Duration
	PacedSpacing  time.Duration
	// UnseenKeep: when a board's list was read only in part, a job missing from it is closed after this long unseen
	UnseenKeep time.Duration
	// BlockedInterval: a site that turned the crawler away (BLOCKED) is tried again after this long
	BlockedInterval time.Duration
	// FailedMaxInterval: a company whose checks keep failing is checked less and less often, but at least this often
	FailedMaxInterval time.Duration
	FactsBatch        int // stored jobs read for their facts per query
}

// HandlerChecker says whether the bot can fill forms on a job board (the applier registry).
type HandlerChecker interface {
	HasHandler(ats atsenum.ATS) bool
}

// JobListener hears about new or changed jobs after a crawl (B6 queues JD analysis).
type JobListener interface {
	JobsChanged(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
	JobsClosed(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
}

type AddCompanyRequest struct {
	CareersURL  string `json:"careersUrl" validate:"required,url,max=500"`
	Name        string `json:"name,omitempty" validate:"omitempty,max=100"`
	CompanyType string `json:"companyType,omitempty" validate:"omitempty,oneof=PRODUCT STARTUP MNC SERVICE"`
}

type UpdateCompanyRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=100" extensions:"x-nullable"`
	CompanyType *string `json:"companyType,omitempty" validate:"omitempty,oneof=PRODUCT STARTUP MNC SERVICE" extensions:"x-nullable"`
	BoardToken  *string `json:"boardToken,omitempty" validate:"omitempty,min=1,max=120" extensions:"x-nullable"`
	IsActive    *bool   `json:"isActive,omitempty" extensions:"x-nullable"`
	// ApplyMode sets the company's mode for everyone (MANUAL is recorded as set by an admin).
	ApplyMode *string `json:"applyMode,omitempty" validate:"omitempty,oneof=AUTO MANUAL" extensions:"x-nullable"`
}

// SetApplyModeRequest is your own apply mode for a company; empty clears it (the company's mode applies again).
type SetApplyModeRequest struct {
	ApplyMode string `json:"applyMode,omitempty" validate:"omitempty,oneof=AUTO MANUAL"`
}

type ListCompaniesRequest struct {
	Query       string `form:"q" validate:"omitempty,max=100"`
	ATS         string `form:"ats" validate:"omitempty,max=24"`
	CompanyType string `form:"type" validate:"omitempty,max=16"`
	Page        int    `form:"page" validate:"omitempty,gte=1"`
	PageSize    int    `form:"pageSize" validate:"omitempty,gte=1,lte=200"`
}

type CompanyResponse struct {
	Id            string                      `json:"id"`
	Name          string                      `json:"name"`
	Slug          string                      `json:"slug"`
	CareersURL    string                      `json:"careersUrl"`
	ATS           atsenum.ATS                 `json:"ats"`
	BoardToken    *string                     `json:"boardToken" extensions:"x-nullable"`
	CompanyType   *string                     `json:"companyType" extensions:"x-nullable"`
	IsActive      bool                        `json:"isActive"`
	Crawlable     bool                        `json:"crawlable"`
	CrawlStatus   crawlstatusenum.CrawlStatus `json:"crawlStatus"`
	OpenJobs      int                         `json:"openJobs"`
	LastCheckedAt *time.Time                  `json:"lastCheckedAt" extensions:"x-nullable"`
	LastSuccessAt *time.Time                  `json:"lastSuccessAt" extensions:"x-nullable"`
	LastError     *string                     `json:"lastError" extensions:"x-nullable"`
	// ApplyMode is the company's mode for everyone; MyApplyMode is your override (null: none).
	ApplyMode       companyapplymodeenum.CompanyApplyMode  `json:"applyMode"`
	ApplyModeReason *applymodereasonenum.ApplyModeReason   `json:"applyModeReason" extensions:"x-nullable"`
	MyApplyMode     *companyapplymodeenum.CompanyApplyMode `json:"myApplyMode" extensions:"x-nullable"`
	DetectStatus    detectstatusenum.DetectStatus          `json:"detectStatus"`
}

type CompanyListResponse struct {
	Companies []CompanyResponse `json:"companies"`
	Total     int64             `json:"total"`
	Page      int               `json:"page"`
	PageSize  int               `json:"pageSize"`
}

type JobSummary struct {
	Id        string     `json:"id"`
	Title     string     `json:"title"`
	Locations []string   `json:"locations"`
	WorkMode  *string    `json:"workMode" extensions:"x-nullable"`
	PostedAt  *time.Time `json:"postedAt" extensions:"x-nullable"`
	ApplyURL  string     `json:"applyUrl"`
}

type CompanyDetailResponse struct {
	CompanyResponse
	Jobs []JobSummary `json:"jobs"`
	// JobsLocked: the company has open jobs the user hasn't opened, on a plan that limits them
	JobsLocked bool `json:"jobsLocked"`
}

type AddCompanyResponse struct {
	Company      CompanyResponse `json:"company"`
	Created      bool            `json:"created"`
	CrawlQueued  bool            `json:"crawlQueued"`
	DetectedFrom string          `json:"detectedFrom"`
	Message      string          `json:"message"`
}

// RecheckResult counts companies switched by the apply-mode recheck.
type RecheckResult struct {
	ToAuto   int
	ToManual int
}

// CrawlResult summarizes one company crawl.
type CrawlResult struct {
	New       int
	Changed   int
	Unchanged int
	Closed    int
}

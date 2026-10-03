package company

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings come from CRAWL_* env settings.
type Settings struct {
	Interval          time.Duration
	MaxJobsPerCompany int
	MaxAttempts       int
	DueBatchSize      int
	DetectTimeout     time.Duration
}

// JobListener hears about new or changed jobs after a crawl (B6 queues JD analysis).
type JobListener interface {
	JobsChanged(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
	JobsClosed(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
}

type AddCompanyRequest struct {
	CareersURL  string `json:"careersUrl" validate:"required,url,max=500"`
	Name        string `json:"name" validate:"omitempty,max=100"`
	CompanyType string `json:"companyType" validate:"omitempty,oneof=PRODUCT STARTUP MNC SERVICE"`
}

type UpdateCompanyRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=100"`
	CompanyType *string `json:"companyType" validate:"omitempty,oneof=PRODUCT STARTUP MNC SERVICE"`
	BoardToken  *string `json:"boardToken" validate:"omitempty,min=1,max=120"`
	IsActive    *bool   `json:"isActive"`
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
	BoardToken    *string                     `json:"boardToken"`
	CompanyType   *string                     `json:"companyType"`
	IsActive      bool                        `json:"isActive"`
	Crawlable     bool                        `json:"crawlable"`
	CrawlStatus   crawlstatusenum.CrawlStatus `json:"crawlStatus"`
	OpenJobs      int                         `json:"openJobs"`
	LastCheckedAt *time.Time                  `json:"lastCheckedAt"`
	LastSuccessAt *time.Time                  `json:"lastSuccessAt"`
	LastError     *string                     `json:"lastError"`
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
	WorkMode  *string    `json:"workMode"`
	PostedAt  *time.Time `json:"postedAt"`
	ApplyURL  string     `json:"applyUrl"`
}

type CompanyDetailResponse struct {
	CompanyResponse
	Jobs []JobSummary `json:"jobs"`
}

type AddCompanyResponse struct {
	Company      CompanyResponse `json:"company"`
	Created      bool            `json:"created"`
	CrawlQueued  bool            `json:"crawlQueued"`
	DetectedFrom string          `json:"detectedFrom"`
	Message      string          `json:"message"`
}

// CrawlResult summarizes one company crawl.
type CrawlResult struct {
	New       int
	Changed   int
	Unchanged int
	Closed    int
}

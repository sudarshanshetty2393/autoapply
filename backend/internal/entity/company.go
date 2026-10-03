package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
)

// Company is a shared directory entry: one crawl serves every user.
type Company struct {
	BaseModel
	Name                string
	Slug                string
	CareersURL          string
	ATS                 atsenum.ATS `gorm:"column:ats"`
	BoardToken          *string
	CompanyType         *string
	IsActive            bool
	CrawlStatus         crawlstatusenum.CrawlStatus
	LastCheckedAt       *time.Time
	LastSuccessAt       *time.Time
	LastError           *string
	ConsecutiveFailures int
	OpenJobs            int
	AddedByUserId       *string
}

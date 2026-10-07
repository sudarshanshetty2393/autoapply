package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/detectstatusenum"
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
	ApplyMode           companyapplymodeenum.CompanyApplyMode `gorm:"default:AUTO"`
	ApplyModeReason     *applymodereasonenum.ApplyModeReason
	DetectStatus        detectstatusenum.DetectStatus `gorm:"default:DONE"`
	ConsecutiveBlocks   int                           // login walls or CAPTCHAs in a row, over all users
}

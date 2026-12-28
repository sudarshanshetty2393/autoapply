package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// ownCareersSites are companies whose Workday site turned our crawler away or listed few jobs, and whose own careers
// site publishes the same jobs and allows crawlers.
var ownCareersSites = []struct{ workdayURL, workdayToken, ats, token, url string }{
	{
		"https://adobe.wd5.myworkdayjobs.com/en-US/external_experienced", "adobe.wd5/external_experienced",
		"PHENOM", "careers.adobe.com/us/en", "https://careers.adobe.com/us/en/search-results",
	},
	{
		"https://barclays.wd3.myworkdayjobs.com/en-US/External_Career_Site_Barclays", "barclays.wd3/External_Career_Site_Barclays",
		"CAREERS_SITE", "search.jobs.barclays/sitemap.xml", "https://search.jobs.barclays/",
	},
	{
		"https://cat.wd5.myworkdayjobs.com/en-US/CaterpillarCareers", "cat.wd5/CaterpillarCareers",
		"JOB_FEED", "careers.caterpillar.com/en/jobs/xml/?rss=true", "https://careers.caterpillar.com/en/jobs/",
	},
	{
		"https://citi.wd5.myworkdayjobs.com/en-US/2", "citi.wd5/2",
		"CAREERS_SITE", "jobs.citi.com/sitemap.xml", "https://jobs.citi.com/",
	},
	{
		"https://fmr.wd1.myworkdayjobs.com/en-US/FidelityCareers", "fmr.wd1/FidelityCareers",
		"JOB_FEED", "jobs.fidelity.com/in/jobs/xml/?rss=true", "https://jobs.fidelity.com/in/jobs/",
	},
	{
		"https://gehc.wd5.myworkdayjobs.com/en-US/GEHC_ExternalSite", "gehc.wd5/GEHC_ExternalSite",
		"PHENOM", "careers.gehealthcare.com/global/en", "https://careers.gehealthcare.com/global/en/search-results",
	},
	{
		"https://lowes.wd5.myworkdayjobs.com/en-US/LWS_External_CS", "lowes.wd5/LWS_External_CS",
		"PHENOM", "talent.lowes.com/in/en", "https://talent.lowes.com/in/en/search-results",
	},
	{
		"https://mastercard.wd1.myworkdayjobs.com/en-US/CorporateCareers", "mastercard.wd1/CorporateCareers",
		"PHENOM", "careers.mastercard.com/us/en", "https://careers.mastercard.com/us/en/search-results",
	},
	{
		"https://micron.wd1.myworkdayjobs.com/en-US/External", "micron.wd1/External",
		"EIGHTFOLD", "careers.micron.com/micron.com", "https://careers.micron.com/careers?domain=micron.com",
	},
	{
		"https://ms.wd5.myworkdayjobs.com/en-US/External", "ms.wd5/External",
		"EIGHTFOLD", "morganstanley.eightfold.ai/morganstanley.com", "https://morganstanley.eightfold.ai/careers?domain=morganstanley.com",
	},
	{
		"https://nvidia.wd5.myworkdayjobs.com/en-US/NVIDIAExternalCareerSite", "nvidia.wd5/NVIDIAExternalCareerSite",
		"EIGHTFOLD", "jobs.nvidia.com/nvidia.com", "https://jobs.nvidia.com/careers?domain=nvidia.com",
	},
	{
		"https://paypal.wd1.myworkdayjobs.com/en-US/jobs", "paypal.wd1/jobs",
		"EIGHTFOLD", "paypal.eightfold.ai/paypal.com", "https://paypal.eightfold.ai/careers?domain=paypal.com",
	},
	{
		"https://philips.wd3.myworkdayjobs.com/en-US/jobs-and-careers", "philips.wd3/jobs-and-careers",
		"PHENOM", "www.careers.philips.com/global/en", "https://www.careers.philips.com/global/en/search-results",
	},
	{
		"https://statestreet.wd1.myworkdayjobs.com/en-US/Global", "statestreet.wd1/Global",
		"PHENOM", "careers.statestreet.com/global/en", "https://careers.statestreet.com/global/en/search-results",
	},
	{
		"https://target.wd5.myworkdayjobs.com/en-US/targetcareers", "target.wd5/targetcareers",
		"CAREERS_SITE", "corporate.target.com/sitemapjob.xml", "https://corporate.target.com/careers",
	},
}

// moveBoard points a company at another board and has it checked again as if new.
const moveBoard = `UPDATE companies SET ats = ?, board_token = ?, careers_url = ?, crawl_status = 'NEVER', last_checked_at = NULL,
	last_error = NULL, consecutive_failures = 0, consecutive_blocks = 0, updated_at = now()
	WHERE ats = ? AND board_token = ? AND deleted_at IS NULL`

// Migration20261228160000_own_careers_sites reads those companies from their own sites. Their first crawl closes the jobs
// stored from Workday and adds the site's own.
func Migration20261228160000_own_careers_sites() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261228160000_own_careers_sites",
		Migrate: func(tx *gorm.DB) error {
			for _, c := range ownCareersSites {
				if err := tx.Exec(moveBoard, c.ats, c.token, c.url, "WORKDAY", c.workdayToken).Error; err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for _, c := range ownCareersSites {
				if err := tx.Exec(moveBoard, "WORKDAY", c.workdayToken, c.workdayURL, c.ats, c.token).Error; err != nil {
					return err
				}
			}
			return nil
		},
	}
}

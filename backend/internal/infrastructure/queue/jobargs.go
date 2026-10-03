package queue

// Job arguments. Each Kind() is the job's name in the river_job table.

const (
	KindExtractResumeText = "extract_resume_text"
)

// ExtractResumeTextArgs asks the worker to read the text out of one confirmed resume version.
type ExtractResumeTextArgs struct {
	VersionId string `json:"versionId"`
}

func (ExtractResumeTextArgs) Kind() string { return KindExtractResumeText }

const (
	KindCrawlDueCompanies = "crawl_due_companies"
	KindCrawlCompany      = "crawl_company"
)

// CrawlDueCompaniesArgs queues a crawl for every company not checked recently (periodic).
type CrawlDueCompaniesArgs struct{}

func (CrawlDueCompaniesArgs) Kind() string { return KindCrawlDueCompanies }

// CrawlCompanyArgs fetches one company's job board.
type CrawlCompanyArgs struct {
	CompanyId string `json:"companyId"`
}

func (CrawlCompanyArgs) Kind() string { return KindCrawlCompany }

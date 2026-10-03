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

const (
	KindAnalyzeJob  = "analyze_jd"
	KindMatchJobs   = "match_jobs"
	KindRematchUser = "rematch_user"

	// QueueLLM runs AI calls with their own small worker pool (LLM_WORKERS).
	QueueLLM = "llm"
)

// AnalyzeJobArgs reads one job description (LLM or keyword analyzer).
type AnalyzeJobArgs struct {
	JobId string `json:"jobId"`
}

func (AnalyzeJobArgs) Kind() string { return KindAnalyzeJob }

// MatchJobsArgs runs filters and scoring for a batch of jobs, for every user or only UserId.
type MatchJobsArgs struct {
	JobIds []string `json:"jobIds"`
	UserId string   `json:"userId,omitempty"`
}

func (MatchJobsArgs) Kind() string { return KindMatchJobs }

// RematchUserArgs re-runs one user's matching over open jobs after their settings changed.
type RematchUserArgs struct {
	UserId string `json:"userId"`
}

func (RematchUserArgs) Kind() string { return KindRematchUser }

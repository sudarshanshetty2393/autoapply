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

const KindRenderResume = "render_resume"

// RenderResumeArgs asks the worker to print a resume built in the builder to PDF and check it.
type RenderResumeArgs struct {
	VersionId string `json:"versionId"`
	Template  string `json:"template"`
}

func (RenderResumeArgs) Kind() string { return KindRenderResume }

const KindReadJobFacts = "read_job_facts"

// ReadJobFactsArgs reads the facts of stored jobs that have none yet (periodic catch-up after a deploy).
type ReadJobFactsArgs struct{}

func (ReadJobFactsArgs) Kind() string { return KindReadJobFacts }

const KindDeleteFiles = "delete_files"

// DeleteFilesArgs removes the stored files of a deleted account.
type DeleteFilesArgs struct {
	Keys []string `json:"keys"`
}

func (DeleteFilesArgs) Kind() string { return KindDeleteFiles }

const KindSettlePayments = "settle_payments"

// SettlePaymentsArgs asks for payment results that never came and tells users whose plan ends soon (periodic).
type SettlePaymentsArgs struct{}

func (SettlePaymentsArgs) Kind() string { return KindSettlePayments }

const KindFollowAlerts = "follow_alerts"

// FollowAlertsArgs looks for new fitting jobs at the companies users follow (periodic).
type FollowAlertsArgs struct{}

func (FollowAlertsArgs) Kind() string { return KindFollowAlerts }

const KindRenderTailored = "render_tailored"

// KindPrintWritten prints a resume from the resume writer.
const KindPrintWritten = "print_written"

type PrintWrittenArgs struct {
	UserId string `json:"userId"`
	DocId  string `json:"docId"`
}

func (PrintWrittenArgs) Kind() string { return KindPrintWritten }

// RenderTailoredArgs asks the worker to print a resume tailored for one match, once the user approved it.
type RenderTailoredArgs struct {
	UserId  string `json:"userId"`
	MatchId string `json:"matchId"`
}

func (RenderTailoredArgs) Kind() string { return KindRenderTailored }

const KindDescribeResumes = "describe_resumes"

// DescribeResumesArgs has the AI read resumes it hasn't read yet (periodic catch-up).
type DescribeResumesArgs struct{}

func (DescribeResumesArgs) Kind() string { return KindDescribeResumes }

const (
	KindCrawlDueCompanies = "crawl_due_companies"
	KindCrawlCompany      = "crawl_company"
	KindDetectCompany     = "detect_company"
	KindRecheckApplyModes = "recheck_apply_modes"
)

// DetectCompanyArgs finds the job board behind a newly added company's careers page, sets its apply mode
// and queues its first crawl.
type DetectCompanyArgs struct {
	CompanyId string `json:"companyId"`
}

func (DetectCompanyArgs) Kind() string { return KindDetectCompany }

// RecheckApplyModesArgs switches companies between AUTO and MANUAL as form handlers come and go (periodic).
type RecheckApplyModesArgs struct{}

func (RecheckApplyModesArgs) Kind() string { return KindRecheckApplyModes }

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
	KindFitReview   = "fit_review"
	KindReviewBest  = "review_best"
	KindMatchJobs   = "match_jobs"
	KindRematchUser = "rematch_user"

	// QueueLLM runs AI calls with their own small worker pool (LLM_WORKERS).
	QueueLLM = "llm"

	// QueueUser runs work a person is waiting on (reading their resume, re-matching after they change their
	// settings) with its own workers (WORKER_USERWORKERS), so it never waits behind a round of crawls.
	QueueUser = "user"

	// PriorityUser puts a job ahead of background work in the same queue (River runs priority 1 first).
	PriorityUser       = 1
	PriorityBackground = 2
)

// AnalyzeJobArgs reads one job description (LLM or keyword analyzer).
type AnalyzeJobArgs struct {
	JobId string `json:"jobId"`
}

func (AnalyzeJobArgs) Kind() string { return KindAnalyzeJob }

// FitReviewArgs has the AI read one user's resume version against one job in full; matching then blends the
// review into the match's score.
type FitReviewArgs struct {
	UserId          string `json:"userId"`
	JobId           string `json:"jobId"`
	ResumeVersionId string `json:"resumeVersionId"`
}

func (FitReviewArgs) Kind() string { return KindFitReview }

// ReviewBestArgs queues AI reviews of a user's best matches that have none. Window is the time the new matches fell in:
// those of one window share a job.
type ReviewBestArgs struct {
	UserId string `json:"userId" river:"unique"`
	Window int64  `json:"window" river:"unique"`
}

func (ReviewBestArgs) Kind() string { return KindReviewBest }

// MatchJobsArgs runs filters and scoring for a batch of jobs, for every user or only UserId.
type MatchJobsArgs struct {
	JobIds []string `json:"jobIds"`
	UserId string   `json:"userId,omitempty"`
}

func (MatchJobsArgs) Kind() string { return KindMatchJobs }

// RematchUserArgs re-runs one user's matching over open jobs after their settings changed.
// Window is the debounce window the change fell in: changes in one window share a job,
// and a change while that job runs gets a new window instead of being dropped as a duplicate.
type RematchUserArgs struct {
	UserId string `json:"userId" river:"unique"`
	Window int64  `json:"window" river:"unique"`
}

func (RematchUserArgs) Kind() string { return KindRematchUser }

const (
	KindApplyNext = "apply_next"
	KindApplyJob  = "apply_job"
	KindApplyNow  = "apply_now"

	// QueueApply runs browser jobs; its size is BROWSER_MAXPAGES.
	QueueApply = "apply"
)

// ApplyNextArgs schedules the next application for every running user (periodic).
type ApplyNextArgs struct{}

func (ApplyNextArgs) Kind() string { return KindApplyNext }

// ApplyJobArgs fills one queued application. Only UserId is unique, so each user has at
// most one application waiting or running.
type ApplyJobArgs struct {
	UserId  string `json:"userId" river:"unique"`
	MatchId string `json:"matchId"`
}

func (ApplyJobArgs) Kind() string { return KindApplyJob }

// ApplyNowArgs is a dry run the user asked for (POST /apply/dry-run/:matchId).
type ApplyNowArgs struct {
	UserId  string `json:"userId"`
	MatchId string `json:"matchId"`
	// Submit: the user's "Submit for real" on this one job (POST /apply/submit/:matchId)
	Submit bool `json:"submit,omitempty"`
}

func (ApplyNowArgs) Kind() string { return KindApplyNow }

const (
	KindNotify       = "notify"
	KindDailySummary = "daily_summary"
)

// NotifyArgs sends one stored notification (Telegram).
type NotifyArgs struct {
	NotificationId string `json:"notificationId"`
}

func (NotifyArgs) Kind() string { return KindNotify }

// DailySummaryArgs checks which users are due their daily summary (periodic).
type DailySummaryArgs struct{}

func (DailySummaryArgs) Kind() string { return KindDailySummary }

const KindCleanup = "cleanup"

// CleanupArgs runs the daily cleanup (periodic).
type CleanupArgs struct{}

func (CleanupArgs) Kind() string { return KindCleanup }

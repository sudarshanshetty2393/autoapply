// Package featureenum names everything a plan limits.
package featureenum

type Feature string

const (
	// counted per period, one credit per job or per use
	JOB_VIEWS   Feature = "JOB_VIEWS"   // jobs opened in Find jobs
	MATCH_VIEWS Feature = "MATCH_VIEWS" // matches opened
	TAILORING   Feature = "TAILORING"
	MESSAGES    Feature = "MESSAGES" // referral messages, cover letters, "why this role"
	AI_REVIEWS  Feature = "AI_REVIEWS"
	JOB_CHECKS  Feature = "JOB_CHECKS" // pasted jobs checked
	REWORDING   Feature = "REWORDING"

	// how many a user may have at once
	RESUMES         Feature = "RESUMES"
	WRITTEN_RESUMES Feature = "WRITTEN_RESUMES"
	SEARCHES        Feature = "SEARCHES"
	FOLLOWS         Feature = "FOLLOWS"

	// in the plan or not
	EXTENSION     Feature = "EXTENSION"
	JOB_REVIEW    Feature = "JOB_REVIEW" // asking the AI to read a job in Find jobs
	REFERRALS     Feature = "REFERRALS"  // who to ask at the company
	SKIPPED_JOBS  Feature = "SKIPPED_JOBS"
	ALERT_DETAILS Feature = "ALERT_DETAILS" // job names in alerts, not only counts
	TEX_FILE      Feature = "TEX_FILE"
	ADD_COMPANY   Feature = "ADD_COMPANY"
	JOB_COMPARE   Feature = "JOB_COMPARE" // a job and a resume side by side
)

// Counted features use credits that refill each period.
var Counted = []Feature{JOB_VIEWS, MATCH_VIEWS, TAILORING, MESSAGES, AI_REVIEWS, JOB_CHECKS, REWORDING}

// Held features limit how many a user has at the same time.
var Held = []Feature{RESUMES, WRITTEN_RESUMES, SEARCHES, FOLLOWS}

// Switches are in a plan or not.
var Switches = []Feature{EXTENSION, JOB_REVIEW, REFERRALS, SKIPPED_JOBS, ALERT_DETAILS, TEX_FILE, ADD_COMPANY, JOB_COMPARE}

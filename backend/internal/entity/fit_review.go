package entity

import "github.com/lib/pq"

// FitReview is the AI's reading of one resume version against one job, both read in full (one per user, job and
// resume version): a fit score with the reasons it fits and the gaps. A match's score blends it with the quick score.
type FitReview struct {
	BaseModel
	UserId          string
	JobId           string
	ResumeVersionId string
	Score           int
	Verdict         string
	Reasons         pq.StringArray `gorm:"type:text[]"`
	Gaps            pq.StringArray `gorm:"type:text[]"`
	Provider        string
}

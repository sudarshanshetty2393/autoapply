package matching

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
)

// Settings come from MATCH_* and LLM_* env settings.
type Settings struct {
	BotEnabled bool // APPLY_BOTENABLED: while false, automatic apply modes wait for the user like the others
	// TitleSkipSamples: title skips are counted; only the newest this many per user are kept as examples
	TitleSkipSamples   int
	TieMargin          float64
	SimilarityFloor    float64
	UsdToInr           float64
	CompanyCooldown    time.Duration
	JobsPerBatch       int
	RematchLookback    time.Duration
	MatchMaxAttempts   int
	AnalyzeMaxAttempts int
	DefaultCompanyCap  int
	RematchDebounce    time.Duration
	FocusPoints        float64
	PickMargin         float64
	PickMax            int
	// FitWeight: the AI review's share of a reviewed match's score (the quick score has the rest).
	FitWeight      float64
	FitMaxAttempts int
	// FirstReviews: a user's best matches that are reviewed ahead of everyone's other reviews, once new matches have been
	// gathered for ReviewDelay
	FirstReviews int
	ReviewDelay  time.Duration
}

// Analyzer is the LLM router (or a test double).
type Analyzer interface {
	HasLLM() bool
	CanEmbed() bool
	AnalyzeJD(ctx context.Context, title string, jd string) (llm.JDAnalysis, error)
	PickResume(ctx context.Context, job string, options []llm.ResumeOption) (int, string, error)
	ReviewFit(ctx context.Context, jobTitle string, company string, jd string, resume string) (llm.FitReview, error)
	Embed(ctx context.Context, text string) ([]float32, error)
}

// SortNewest lists the newest postings first.
const SortNewest = "new"

type ListMatchesRequest struct {
	Status          string  `form:"status" validate:"omitempty,max=60"`
	SearchProfileId string  `form:"profileId" validate:"omitempty,max=32"`
	MinScore        float64 `form:"minScore" validate:"omitempty,gte=0,lte=100"`
	Sort            string  `form:"sort" validate:"omitempty,oneof=new"`
	Page            int     `form:"page" validate:"omitempty,gte=1"`
	PageSize        int     `form:"pageSize" validate:"omitempty,gte=1,lte=200"`
}

type ListSkippedRequest struct {
	SearchProfileId string `form:"profileId" validate:"omitempty,max=32"`
	Page            int    `form:"page" validate:"omitempty,gte=1"`
	PageSize        int    `form:"pageSize" validate:"omitempty,gte=1,lte=200"`

	// Stage is the filter step that skipped the job.
	Stage string `form:"stage" validate:"omitempty,oneof=DEDUP FRESHNESS TITLE LOCATION EXPERIENCE COMPANY CTC CATEGORY SKILLS SCORE"`
}

type ApproveRequest struct {
	ResumeId string `json:"resumeId,omitempty" validate:"omitempty,max=32"`
}

type SaveSalaryBandRequest struct {
	CompanyId string  `json:"companyId" validate:"required,max=32"`
	Level     string  `json:"level" validate:"required,oneof=SDE-1 SDE-2 SENIOR STAFF"`
	MinLpa    float64 `json:"minLpa,omitempty" validate:"gt=0,lte=1000"`
	MaxLpa    float64 `json:"maxLpa,omitempty" validate:"gt=0,lte=1000"`
}

type MatchJob struct {
	Id        string  `json:"id"`
	Title     string  `json:"title"`
	Company   string  `json:"company"`
	Locations string  `json:"locations"`
	WorkMode  *string `json:"workMode" extensions:"x-nullable"`
	ApplyURL  string  `json:"applyUrl"`
}

type MatchResume struct {
	Id        string                    `json:"id"`
	Name      string                    `json:"name"`
	VersionId string                    `json:"versionId"`
	VersionNo int                       `json:"versionNo"`
	Pick      resumepickenum.ResumePick `json:"pick"`
	// Why this resume, e.g. "resumeJava: Java backend developer; its main stack has Java, Spring Boot"
	Reason *string `json:"reason" extensions:"x-nullable"`
}

type MatchResponse struct {
	Id              string                      `json:"id"`
	Status          matchstatusenum.MatchStatus `json:"status"`
	Score           float64                     `json:"score"`
	Tier            int                         `json:"tier"`
	Reason          string                      `json:"reason"`
	MissingSkills   []string                    `json:"missingSkills"`
	CtcEstimateLpa  *float64                    `json:"ctcEstimateLpa" extensions:"x-nullable"`
	CtcSource       ctcsourceenum.CtcSource     `json:"ctcSource"`
	SearchProfileId string                      `json:"searchProfileId"`
	PostedAt        *time.Time                  `json:"postedAt" extensions:"x-nullable"`
	Job             MatchJob                    `json:"job"`
	Resume          MatchResume                 `json:"resume"`
	// Locked: not opened on a plan that limits it; then only the status, the kind of work, cities and work mode are set
	Locked bool     `json:"locked"`
	Kind   string   `json:"kind"`
	Cities []string `json:"cities"`

	StatusReason *string `json:"statusReason" extensions:"x-nullable"`
	// Fit is the AI's review of the match's resume against the job (nil until it has read them)
	Fit       *FitResponse `json:"fit" extensions:"x-nullable"`
	CreatedAt time.Time    `json:"createdAt"`
}

// FitResponse: how well the resume fits the job, read together by the AI, why, and what it doesn't show.
type FitResponse struct {
	Score   int      `json:"score"`
	Verdict string   `json:"verdict"`
	Reasons []string `json:"reasons"`
	Gaps    []string `json:"gaps"`
}

type MatchListResponse struct {
	Matches  []MatchResponse `json:"matches"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

type AnalysisResponse struct {
	RoleCategory       string   `json:"roleCategory"`
	MustHaveSkills     []string `json:"mustHaveSkills"`
	NiceToHaveSkills   []string `json:"niceToHaveSkills"`
	Seniority          string   `json:"seniority"`
	Domain             string   `json:"domain"`
	ExperienceMinYears *int     `json:"experienceMinYears" extensions:"x-nullable"`
	ExperienceMaxYears *int     `json:"experienceMaxYears" extensions:"x-nullable"`
	Provider           string   `json:"provider"`
}

type MatchDetailResponse struct {
	MatchResponse
	ScoreBreakdown map[string]string `json:"scoreBreakdown"`
	Analysis       *AnalysisResponse `json:"analysis" extensions:"x-nullable"`
	// Abroad: the job is outside India; Sponsorship says what its description says about a work visa
	// (YES, NO or UNKNOWN), only for jobs abroad
	Abroad      bool   `json:"abroad"`
	Sponsorship string `json:"sponsorship"`
}

type SkippedResponse struct {
	JobId           string    `json:"jobId"`
	JobTitle        string    `json:"jobTitle"`
	Company         string    `json:"company"`
	SearchProfileId string    `json:"searchProfileId"`
	Stage           string    `json:"stage"`
	Reason          string    `json:"reason"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// SkipReasonCount is how many jobs one title reason skipped ("title contains \"Senior\""), over the kept days.
type SkipReasonCount struct {
	Reason string `json:"reason"`
	Jobs   int    `json:"jobs"`
}

type SkippedListResponse struct {
	// Locked: the plan shows only the counts
	Locked  bool              `json:"locked"`
	Skipped []SkippedResponse `json:"skipped"`
	// TitleCounts: jobs skipped for their title are counted, not listed one by one (only a few examples are)
	TitleCounts []SkipReasonCount `json:"titleCounts"`
	Total       int64             `json:"total"`
	Page        int               `json:"page"`
	PageSize    int               `json:"pageSize"`
}

type SalaryBandResponse struct {
	CompanyId string  `json:"companyId"`
	Level     string  `json:"level"`
	MinLpa    float64 `json:"minLpa"`
	MaxLpa    float64 `json:"maxLpa"`
	Source    string  `json:"source"`
	Yours     bool    `json:"yours"`
}

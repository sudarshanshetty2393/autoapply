package discover

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/referralstatusenum"
)

// Settings come from DISCOVER_* env settings.
type Settings struct {
	DefaultDays  int
	SeenDays     int // jobs their board hasn't shown for this long are left out
	PageSize     int
	MaxTextChars int
	FitWeight    float64 // the AI review's share of a reviewed job's score
	WebBaseURL   string
	AlertMinFit  int // the lowest fit an alert about a followed company names
	AlertJobs    int // jobs named in one alert
	Referral     ReferralSettings
}

// ReferralSettings come from REFERRAL_* env settings.
type ReferralSettings struct {
	ShowPeople        int
	MinPeople         int           // fewer found: no credit is used
	Keep              time.Duration // a search is reused for every user this long
	Retry             time.Duration // … and one that found too few this long
	SearchesPerAsk    int
	MaxSearchesPerDay int // over all users
	Rewrites          int
	Hidden            []string // profiles (the end of their address) of people who asked not to be shown
}

// ListRequest is a Find jobs search. Mine narrows it to the kinds of work, places and years of the user's own search.
type ListRequest struct {
	Text      string `form:"q" validate:"omitempty,max=100"`
	Mine      bool   `form:"mine"`
	Saved     bool   `form:"saved"`
	Followed  bool   `form:"followed"`                           // only at companies the user follows
	Kinds     string `form:"kinds" validate:"omitempty,max=300"` // comma-separated job categories
	Cities    string `form:"cities" validate:"omitempty,max=300"`
	WorkModes string `form:"modes" validate:"omitempty,max=40"`
	Band      string `form:"band" validate:"omitempty,oneof=FRESHER JUNIOR MID SENIOR"`
	Skill     string `form:"skill" validate:"omitempty,max=40"`
	CompanyId string `form:"companyId" validate:"omitempty,max=32"`
	Abroad    bool   `form:"abroad"` // also jobs outside India
	Days      int    `form:"days" validate:"omitempty,gte=1,lte=90"`
	MinFit    int    `form:"minFit" validate:"omitempty,gte=0,lte=100"`
	Sort      string `form:"sort" validate:"omitempty,oneof=fit new"`
	Page      int    `form:"page" validate:"omitempty,gte=1,lte=500"`
}

// JobCard is one job in the list.
type JobCard struct {
	Id string `json:"id"`
	// Locked: not opened on a plan that limits it; then only the kind of work, cities, work mode, age and fit are set
	Locked      bool        `json:"locked"`
	Kind        string      `json:"kind"`   // a job category, SOFTWARE or ""; only when locked
	Cities      []string    `json:"cities"` // only when locked
	Title       string      `json:"title"`
	Company     string      `json:"company"`
	CompanyId   string      `json:"companyId"`
	Locations   []string    `json:"locations"`
	WorkMode    *string     `json:"workMode" extensions:"x-nullable"`
	ExpMin      *int        `json:"expMin" extensions:"x-nullable"`
	ExpMax      *int        `json:"expMax" extensions:"x-nullable"`
	SalaryMin   *float64    `json:"salaryMin" extensions:"x-nullable"`
	SalaryMax   *float64    `json:"salaryMax" extensions:"x-nullable"`
	Currency    *string     `json:"salaryCurrency" extensions:"x-nullable"`
	Period      *string     `json:"salaryPeriod" extensions:"x-nullable"`
	PostedAt    time.Time   `json:"postedAt"`
	ApplyURL    string      `json:"applyUrl"`
	ATS         atsenum.ATS `json:"ats"`
	Fit         int         `json:"fit"` // quick score, 0-100
	FitLabel    string      `json:"fitLabel"`
	Have        []string    `json:"have"`    // skills the job asks for that the resume shows
	Missing     []string    `json:"missing"` // … and that it doesn't
	Saved       bool        `json:"saved"`
	MatchId     string      `json:"matchId"` // the user's match for this job, "" when none
	MatchStatus string      `json:"matchStatus"`
}

type ListResponse struct {
	Jobs     []JobCard `json:"jobs"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
	// how many of Total are strong, good and fair fits
	Strong int `json:"strong"`
	Good   int `json:"good"`
	Fair   int `json:"fair"`
	// ResumeName is the resume jobs are scored against; "" when the user has none ready (then nothing is scored)
	ResumeName string `json:"resumeName"`
}

// PeopleLink is a search the user opens themselves to find someone to ask at the company.
type PeopleLink struct {
	Label string `json:"label"`
	Why   string `json:"why"`
	URL   string `json:"url"`
}

// DetailResponse is what the job page shows beside the posting.
type DetailResponse struct {
	JobCard
	JdText string       `json:"jdText"`
	Checks []Check      `json:"checks"`
	People []PeopleLink `json:"people"`
	Open   bool         `json:"open"`
	// Referral is set once the user asked for one for this job
	Referral    *ReferralResponse `json:"referral" extensions:"x-nullable"`
	BotCanFill  bool              `json:"botCanFill"` // the bot can fill this job's form
	Review      *Review           `json:"review" extensions:"x-nullable"`
	CanReview   bool              `json:"canReview"`
	DraftsLeft  int               `json:"draftsLeft"` // credits; -1: no limit
	DraftTries  int               `json:"draftTries"` // drafts still free for this job
	ResumeName  string            `json:"resumeName"`
	ContactName string            `json:"contactName"`
}

// Review is the AI's reading of the resume against the job.
type Review struct {
	Score   int      `json:"score"`
	Verdict string   `json:"verdict"`
	Reasons []string `json:"reasons"`
	Gaps    []string `json:"gaps"`
}

// CheckRequest checks a job found elsewhere: by its link when we have it, else by its pasted description.
type CheckRequest struct {
	URL   string `json:"url" validate:"omitempty,url,max=1000"`
	Title string `json:"title" validate:"omitempty,max=200"`
	Text  string `json:"text"`
}

type CheckResponse struct {
	JobId      string   `json:"jobId"` // set when it is a job we have: open its page
	Fit        int      `json:"fit"`
	FitLabel   string   `json:"fitLabel"`
	Checks     []Check  `json:"checks"`
	Have       []string `json:"have"`
	Missing    []string `json:"missing"`
	ResumeName string   `json:"resumeName"`
}

// CompareResponse is a job beside one resume.
type CompareResponse struct {
	JobId      string          `json:"jobId"`
	Title      string          `json:"title"`
	Company    string          `json:"company"`
	ResumeId   string          `json:"resumeId"`
	ResumeName string          `json:"resumeName"`
	Checks     []Check         `json:"checks"` // kind of work and experience
	Skills     []CompareSkill  `json:"skills"` // must-haves first
	Resumes    []CompareResume `json:"resumes"`
}

// CompareSkill is one skill the job asks for.
type CompareSkill struct {
	Skill string `json:"skill"`
	// Need is what the AI's reading of the posting says; MENTIONED when the posting hasn't been read by it
	Need     string     `json:"need" enums:"MUST,NICE,MENTIONED"`
	Status   string     `json:"status" enums:"SHOWN,LISTED,MISSING"` // LISTED: named, but no line shows it in use
	JobSays  string     `json:"jobSays"`                             // the posting's own words, "" when not found
	Evidence []Evidence `json:"evidence"`
}

// Evidence is a line of the resume that shows a skill.
type Evidence struct {
	Text  string `json:"text"`
	Where string `json:"where"`
	// Through is the skill the line names when it only implies the asked one (Spring Boot shows Java)
	Through string `json:"through"`
}

// CompareResume is how many of the job's skills one of the user's resumes has.
type CompareResume struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Has   int    `json:"has"`
	Total int    `json:"total"`
}

type DraftRequest struct {
	Kind string `json:"kind" validate:"required,oneof=COVER_LETTER WHY_ROLE"`
}

type DraftResponse struct {
	Subject    string   `json:"subject"`
	Body       string   `json:"body"`
	Removed    []string `json:"removed"`    // sentences the fact check took out
	DraftsLeft int      `json:"draftsLeft"` // credits; -1: no limit
	DraftTries int      `json:"draftTries"` // drafts still free for this job
}

// ReferralResponse is whom to ask about a job and what to send. The texts have no greeting: the web app adds each
// person's first name.
type ReferralResponse struct {
	People       []ReferralPerson `json:"people"`
	Message      string           `json:"message"`
	Note         string           `json:"note"`         // short enough for a LinkedIn connection note
	Enough       bool             `json:"enough"`       // false: too few people found, no credit was used
	RewritesLeft int              `json:"rewritesLeft"` // times the AI may still write the texts again
}

type ReferralPerson struct {
	Id        string                            `json:"id"`
	URL       string                            `json:"url"`
	Name      string                            `json:"name"`
	FirstName string                            `json:"firstName"`
	Role      string                            `json:"role"`
	Why       string                            `json:"why"`
	Status    referralstatusenum.ReferralStatus `json:"status"`
	StatusAt  *time.Time                        `json:"statusAt" extensions:"x-nullable"`
}

type ReferralTexts struct {
	Message string `json:"message" validate:"required,max=4000"`
	Note    string `json:"note" validate:"required,max=300"`
}

type MarkPersonRequest struct {
	PersonId string `json:"personId" validate:"required,max=300"`
	Status   string `json:"status" validate:"required,oneof=NOT_ASKED ASKED REPLIED WRONG"`
}

type PickResponse struct {
	MatchId string `json:"matchId"`
}

type FollowedResponse struct {
	CompanyIds []string `json:"companyIds"`
}

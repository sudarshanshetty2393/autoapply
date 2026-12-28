package apply

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings come from APPLY_* env settings.
type Settings struct {
	BotEnabled           bool // false: nothing is filled for anyone; approved matches go to the Manual apply list
	SubmitEnabled        bool
	MinGap               time.Duration
	MaxGap               time.Duration
	MaxAttempts          int
	StaleAfter           time.Duration
	CompanyLimitWindow   time.Duration
	AnswerMatchThreshold float64
	MaxQuestionLength    int
	MaxListItems         int
	UnsupportedPerTick   int
	ManualParkPerTick    int // queued matches moved to the Manual apply list per scheduling pass, for every user
	MaxNewAnswers        int
	ExtensionAnswerTime  time.Duration // how long one extension step's answers may take (EXTENSION_ANSWERSECONDS)
	BlocksBeforeManual   int           // login walls or CAPTCHAs in a row before a company switches to MANUAL
	ManualArchiveAfter   time.Duration // pending Manual apply items older than this are archived
	ManualSnoozeDays     int
	LiveFailureStop      int // refused or unsure submissions in a row before live applying pauses
}

// FieldAI maps an unusual form label to one of the given keys (the LLM router).
type FieldAI interface {
	CanMapFields() bool
	MapField(ctx context.Context, label string, keys []string) (string, error)
}

// Controls is what the apply engine needs from the master switch.
type Controls interface {
	CanRun(ctx context.Context, userId string) (control.CanRunResult, httperror.AppError)
	CheckSetup(ctx context.Context, userId string) (string, httperror.AppError)
	GetOrCreate(ctx context.Context, userId string) (entity.UserControls, httperror.AppError)
	PauseWithReason(ctx context.Context, userId string, reason string) httperror.AppError
}

// Recorder writes the application history record inside the caller's transaction.
type Recorder interface {
	Record(ctx context.Context, tx *gorm.DB, in history.RecordInput) (entity.Application, httperror.AppError)
}

// Notifier tells the user about finished, blocked or failed applications (Telegram, B8).
type Notifier interface {
	AttemptFinished(ctx context.Context, attempt entity.ApplyAttempt, item *entity.ManualApplyItem) httperror.AppError
	CompanySwitchedToManual(ctx context.Context, userIds []string, company entity.Company) httperror.AppError
	LiveApplyingPaused(ctx context.Context, userId string, reason string) httperror.AppError
}

type UpcomingItem struct {
	MatchId    string     `json:"matchId"`
	JobId      string     `json:"jobId"`
	JobTitle   string     `json:"jobTitle"`
	Company    string     `json:"company"`
	Score      float64    `json:"score"`
	Tier       int        `json:"tier"`
	ResumeName string     `json:"resumeName"`
	ApplyURL   string     `json:"applyUrl"`
	PostedAt   *time.Time `json:"postedAt" extensions:"x-nullable"`
}

type UpcomingResponse struct {
	NextApplyAt   *time.Time           `json:"nextApplyAt" extensions:"x-nullable"`
	DryRun        bool                 `json:"dryRun"`
	SubmitEnabled bool                 `json:"submitEnabled"`
	CanRun        control.CanRunResult `json:"canRun"`
	Items         []UpcomingItem       `json:"items"`
	Total         int64                `json:"total"`
}

type DryRunResponse struct {
	Message string `json:"message"`
	MatchId string `json:"matchId"`
}

type ListManualRequest struct {
	Status   string `form:"status" validate:"omitempty,max=80"` // one status or several, comma-separated; PENDING when empty
	Reason   string `form:"reason" validate:"omitempty,max=16"`
	Page     int    `form:"page" validate:"omitempty,gte=1"`
	PageSize int    `form:"pageSize" validate:"omitempty,gte=1,lte=200"`
}

type ManualJob struct {
	Id       string     `json:"id"`
	Title    string     `json:"title"`
	Company  string     `json:"company"`
	ApplyURL string     `json:"applyUrl"`
	PostedAt *time.Time `json:"postedAt" extensions:"x-nullable"`
}

type ManualResume struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	VersionId string `json:"versionId"`
	VersionNo int    `json:"versionNo"`
}

type ManualItemResponse struct {
	Id            string                        `json:"id"`
	MatchId       string                        `json:"matchId"`
	Status        manualstatusenum.ManualStatus `json:"status"`
	Reason        manualreasonenum.ManualReason `json:"reason"`
	Detail        string                        `json:"detail"`
	Job           ManualJob                     `json:"job"`
	Resume        ManualResume                  `json:"resume"`
	MatchScore    *float64                      `json:"matchScore" extensions:"x-nullable"`
	MatchReason   *string                       `json:"matchReason" extensions:"x-nullable"`
	Tier          int                           `json:"tier"`
	Answers       []entity.FilledAnswer         `json:"answers"`
	HasScreenshot bool                          `json:"hasScreenshot"`
	Questions     []QuestionResponse            `json:"questions,omitempty"`
	SnoozeUntil   *time.Time                    `json:"snoozeUntil" extensions:"x-nullable"`
	CreatedAt     time.Time                     `json:"createdAt"`
	ResolvedAt    *time.Time                    `json:"resolvedAt" extensions:"x-nullable"`
}

type ManualListResponse struct {
	Items        []ManualItemResponse `json:"items"`
	Total        int64                `json:"total"`
	PendingCount int64                `json:"pendingCount"`
	Page         int                  `json:"page"`
	PageSize     int                  `json:"pageSize"`
}

// CopyPanel holds the values application forms ask for most, ready to copy.
type CopyPanel struct {
	FullName         *string          `json:"fullName" extensions:"x-nullable"`
	Email            *string          `json:"email" extensions:"x-nullable"`
	Phone            *string          `json:"phone" extensions:"x-nullable"`
	LinkedIn         *string          `json:"linkedIn" extensions:"x-nullable"`
	GitHub           *string          `json:"gitHub" extensions:"x-nullable"`
	Portfolio        *string          `json:"portfolio" extensions:"x-nullable"`
	CurrentCity      *string          `json:"currentCity" extensions:"x-nullable"`
	NoticePeriodDays *int             `json:"noticePeriodDays" extensions:"x-nullable"`
	CurrentCtcLpa    *float64         `json:"currentCtcLpa" extensions:"x-nullable"`
	ExpectedCtcLpa   *float64         `json:"expectedCtcLpa" extensions:"x-nullable"`
	Answers          []PreparedAnswer `json:"answers"`
}

// PreparedAnswer is a ready answer: what the bot filled for this form, or a saved answer.
type PreparedAnswer struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type ManualDetailsResponse struct {
	Item              ManualItemResponse `json:"item"`
	ApplyURL          string             `json:"applyUrl"`
	JdSnapshot        string             `json:"jdSnapshot"`
	ResumeDownloadURL string             `json:"resumeDownloadUrl"`
	ResumeFileName    string             `json:"resumeFileName"`
	CopyPanel         CopyPanel          `json:"copyPanel"`
}

type ListQuestionsRequest struct {
	Status string `form:"status" validate:"omitempty,oneof=OPEN ANSWERED"`
}

type QuestionResponse struct {
	Id          string                            `json:"id"`
	Label       string                            `json:"label"`
	FieldKind   string                            `json:"fieldKind"`
	Options     []string                          `json:"options"`
	Status      questionstatusenum.QuestionStatus `json:"status"`
	Occurrences int                               `json:"occurrences"`
	LastCompany *string                           `json:"lastCompany" extensions:"x-nullable"`
	AnswerKey   *string                           `json:"answerKey" extensions:"x-nullable"`
	UpdatedAt   time.Time                         `json:"updatedAt"`
}

type AnswerQuestionRequest struct {
	Value string `json:"value" validate:"required,max=5000"`
}

type AnswerQuestionResponse struct {
	Question QuestionResponse `json:"question"`
	Requeued int              `json:"requeued"`
}

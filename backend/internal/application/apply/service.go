package apply

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/riverqueue/river/rivertype"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/browser"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type ApplyService interface {
	// Tick is the periodic apply_next job: recover crashed attempts, expire closed queue
	// items and schedule the next application for every running user.
	Tick(ctx context.Context) httperror.AppError
	// ListApproved puts a match the user just approved in the Manual apply list at once (only while the bot is off).
	ListApproved(ctx context.Context, userId string, matchId string) httperror.AppError
	// ScheduleNext queues the user's next application after a human-like gap.
	ScheduleNext(ctx context.Context, userId string) httperror.AppError
	// RunAttempt fills one application form (apply_job and apply_now jobs).
	RunAttempt(ctx context.Context, req AttemptRequest) httperror.AppError

	ListUpcoming(ctx context.Context, userId string) (UpcomingResponse, httperror.AppError)
	QueueDryRun(ctx context.Context, userId string, matchId string) (DryRunResponse, httperror.AppError)
	QueueSubmit(ctx context.Context, userId string, matchId string) (DryRunResponse, httperror.AppError)

	// TidyManualList expires, wakes and archives Manual apply items (every scheduler pass).
	TidyManualList(ctx context.Context) httperror.AppError
	ListManual(ctx context.Context, userId string, req ListManualRequest) (ManualListResponse, httperror.AppError)
	GetManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError)
	GetManualDetails(ctx context.Context, userId string, id string) (ManualDetailsResponse, httperror.AppError)
	GetScreenshot(ctx context.Context, userId string, id string) (storage.FileObject, httperror.AppError)
	MarkManualApplied(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError)
	SkipManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError)
	SnoozeManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError)
	CompleteFromExtension(ctx context.Context, userId string, id string, req ExtensionCompleteRequest) (ManualItemResponse, httperror.AppError)
	FillData(ctx context.Context, userId string, id string) (FillDataResponse, httperror.AppError)
	ResumeFile(ctx context.Context, userId string, id string) (ResumeDownload, httperror.AppError)
	ResolveFields(ctx context.Context, userId string, id string, req ResolveFieldsRequest) (ResolveFieldsResponse, httperror.AppError)
	LookupItem(ctx context.Context, userId string, rawURL string) (LookupResponse, httperror.AppError)

	ListQuestions(ctx context.Context, userId string, req ListQuestionsRequest) ([]QuestionResponse, httperror.AppError)
	AnswerQuestion(ctx context.Context, userId string, id string, req AnswerQuestionRequest) (AnswerQuestionResponse, httperror.AppError)
}

// AttemptRequest is one apply_job (scheduled) or apply_now (Manual dry run) job.
type AttemptRequest struct {
	UserId  string
	MatchId string
	Manual  bool
	Final   bool // last River attempt: a page error now marks the application FAILED
	// SubmitNow submits this one job for real (the user's "Submit for real" on a complete dry run), even with
	// dry run on; the server's APPLY_SUBMITENABLED and the handler's submit support still have to allow it
	SubmitNow bool
}

type applyService struct {
	repo            repository.Repository
	jobQueue        queue.JobQueue
	controls        Controls
	registry        *applier.Registry
	pool            browser.Pool
	files           storage.FileStorage
	fieldAI         FieldAI
	recorder        Recorder
	notifier        Notifier
	settings        Settings
	maxAnswerLength int
	now             func() time.Time
	gap             func() time.Duration
}

func NewApplyService(
	repo repository.Repository,
	jobQueue queue.JobQueue,
	controls Controls,
	registry *applier.Registry,
	pool browser.Pool,
	files storage.FileStorage,
	fieldAI FieldAI,
	recorder Recorder,
	notifier Notifier,
	settings Settings,
	maxAnswerLength int,
) ApplyService {
	s := &applyService{
		repo:            repo,
		jobQueue:        jobQueue,
		controls:        controls,
		registry:        registry,
		pool:            pool,
		files:           files,
		fieldAI:         fieldAI,
		recorder:        recorder,
		notifier:        notifier,
		settings:        settings,
		maxAnswerLength: maxAnswerLength,
		now:             time.Now,
	}
	s.gap = s.randomGap

	return s
}

// randomGap is a human-like pause between applications (APPLY_MINGAPSECONDS..MAXGAPSECONDS).
func (s *applyService) randomGap() time.Duration {
	spread := s.settings.MaxGap - s.settings.MinGap
	if spread <= 0 {
		return s.settings.MinGap
	}

	return s.settings.MinGap + time.Duration(rand.Int64N(int64(spread))) //nolint:gosec // pacing, not security
}

// pendingStates are the River states that count as "already waiting or running".
func pendingStates() []rivertype.JobState {
	return []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}
}

func pageOf(page int, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defaultPageSize
	}

	return page, size
}

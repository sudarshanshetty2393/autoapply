package matching

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/pgvector/pgvector-go"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// ErrRateLimited asks the worker to wait (River snooze) before analysing again.
type ErrRateLimited struct{ Wait time.Duration }

func (e *ErrRateLimited) Error() string { return "llm rate limited" }

type MatchingService interface {
	// listeners for other modules
	JobsChanged(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
	JobsClosed(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError
	SearchSettingsChanged(ctx context.Context, userId string) httperror.AppError
	ResumeChanged(ctx context.Context, userId string) httperror.AppError
	CancelQueued(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)

	// worker jobs
	AnalyzeJob(ctx context.Context, jobId string) error
	ReviewFit(ctx context.Context, args queue.FitReviewArgs) error
	MatchJobs(ctx context.Context, jobIds []string, onlyUserId string) httperror.AppError
	RematchUser(ctx context.Context, userId string) httperror.AppError
	ReviewBest(ctx context.Context, userId string) httperror.AppError

	// API
	ListMatches(ctx context.Context, userId string, req ListMatchesRequest) (MatchListResponse, httperror.AppError)
	GetMatch(ctx context.Context, userId string, id string) (MatchDetailResponse, httperror.AppError)
	OpenMatch(ctx context.Context, userId string, id string) (MatchDetailResponse, httperror.AppError)
	ApproveMatch(ctx context.Context, userId string, id string, req ApproveRequest) (MatchResponse, httperror.AppError)
	RejectMatch(ctx context.Context, userId string, id string) (MatchResponse, httperror.AppError)
	ListSkipped(ctx context.Context, userId string, req ListSkippedRequest) (SkippedListResponse, httperror.AppError)
	ListSalaryBands(ctx context.Context, userId string, companyId string) ([]SalaryBandResponse, httperror.AppError)
	SaveSalaryBand(ctx context.Context, userId string, req SaveSalaryBandRequest) (SalaryBandResponse, httperror.AppError)
}

type matchingService struct {
	repo      repository.Repository
	jobQueue  queue.JobQueue
	files     FileDeleter
	plans     plan.Gate
	analyzer  Analyzer
	evaluator Evaluator
	settings  Settings
	reviewing sync.Map // fit reviews being asked right now, by user, job and version
	now       func() time.Time
}

// FileDeleter removes stored files (a tailored resume a match no longer uses).
type FileDeleter interface {
	Delete(ctx context.Context, key string) httperror.AppError
}

func NewMatchingService(
	repo repository.Repository, jobQueue queue.JobQueue, analyzer Analyzer, files FileDeleter, plans plan.Gate, settings Settings,
) MatchingService {
	return &matchingService{
		repo:     repo,
		jobQueue: jobQueue,
		files:    files,
		plans:    plans,
		analyzer: analyzer,
		evaluator: Evaluator{
			TieMargin: settings.TieMargin, SimilarityFloor: settings.SimilarityFloor, UsdToInr: settings.UsdToInr,
			FocusPoints: settings.FocusPoints, PickMargin: settings.PickMargin, PickMax: settings.PickMax,
		},
		settings: settings,
		now:      time.Now,
	}
}

// JobsChanged queues matching for new or changed jobs, in batches.
func (s *matchingService) JobsChanged(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError {
	for start := 0; start < len(jobIds); start += s.settings.JobsPerBatch {
		end := min(start+s.settings.JobsPerBatch, len(jobIds))
		if err := s.jobQueue.Enqueue(ctx, queue.MatchJobsArgs{JobIds: jobIds[start:end]},
			&river.InsertOpts{MaxAttempts: s.settings.MatchMaxAttempts}, db); err != nil {
			return err
		}
	}

	return nil
}

// JobsClosed expires matches of closed jobs that were not applied to yet.
func (s *matchingService) JobsClosed(ctx context.Context, jobIds []string, db *gorm.DB) httperror.AppError {
	return s.repo.UserJobMatchRepository.ExpireForJobs(ctx, jobIds, db)
}

func (s *matchingService) SearchSettingsChanged(ctx context.Context, userId string) httperror.AppError {
	return s.queueRematch(ctx, userId)
}

func (s *matchingService) ResumeChanged(ctx context.Context, userId string) httperror.AppError {
	return s.queueRematch(ctx, userId)
}

func (s *matchingService) CancelQueued(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	return s.repo.UserJobMatchRepository.CancelQueued(ctx, userId, db)
}

// window numbers the stretch of time now falls in and says when it closes.
func (s *matchingService) window(length time.Duration) (int64, time.Time) {
	if length <= 0 {
		length = time.Second
	}
	n := s.now().UnixNano() / int64(length)

	return n, time.Unix(0, (n+1)*int64(length))
}

func (s *matchingService) queueRematch(ctx context.Context, userId string) httperror.AppError {
	// run once the debounce window closes, so every change made in it is visible to the job
	window, runAt := s.window(s.settings.RematchDebounce)

	return s.jobQueue.Enqueue(ctx, queue.RematchUserArgs{UserId: userId, Window: window}, &river.InsertOpts{
		Queue:       queue.QueueUser,
		MaxAttempts: s.settings.MatchMaxAttempts,
		ScheduledAt: runAt,
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: waitingStates()},
	}, nil)
}

// RematchUser clears the user's skip log and queues matching over recent open jobs.
func (s *matchingService) RematchUser(ctx context.Context, userId string) httperror.AppError {
	profiles, err := s.repo.SearchProfileRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return err
	}

	if err := s.repo.SkippedJobRepository.DeleteAllForUser(ctx, userId, nil); err != nil {
		return err
	}

	if err := s.refreshPicked(ctx, userId); err != nil {
		return err
	}

	maxDays := 0
	for _, p := range profiles {
		if p.IsEnabled {
			maxDays = max(maxDays, p.FreshnessDays)
		}
	}

	if maxDays == 0 {
		return nil
	}

	lookback := min(time.Duration(maxDays)*24*time.Hour, s.settings.RematchLookback)

	jobIds, err := s.repo.JobRepository.GetOpenIds(ctx, s.now().Add(-lookback), nil)
	if err != nil {
		return err
	}

	for start := 0; start < len(jobIds); start += s.settings.JobsPerBatch {
		end := min(start+s.settings.JobsPerBatch, len(jobIds))
		if err := s.jobQueue.Enqueue(ctx, queue.MatchJobsArgs{JobIds: jobIds[start:end], UserId: userId},
			&river.InsertOpts{Queue: queue.QueueUser, MaxAttempts: s.settings.MatchMaxAttempts}, nil); err != nil {
			return err
		}
	}

	logger.GetLogger().InfoCtx(ctx, "rematching user %s over %d open jobs", userId, len(jobIds))

	return nil
}

// AnalyzeJob reads the job's JD once (cached by JD hash for every user), then queues matching.
func (s *matchingService) AnalyzeJob(ctx context.Context, jobId string) error {
	job, appErr := s.repo.JobRepository.GetById(ctx, jobId, nil)
	if appErr != nil {
		return (*httperror.HTTPError)(appErr)
	}

	if job == nil || job.Status != jobstatusenum.OPEN {
		return nil
	}

	existing, appErr := s.repo.JDAnalysisRepository.GetByHash(ctx, job.JdHash, nil)
	if appErr != nil {
		return (*httperror.HTTPError)(appErr)
	}

	if existing == nil || (existing.Provider == llm.ProviderKeyword && s.analyzer.HasLLM()) {
		if err := s.analyze(ctx, *job); err != nil {
			return err
		}
	}

	if err := s.jobQueue.Enqueue(ctx, queue.MatchJobsArgs{JobIds: []string{jobId}},
		&river.InsertOpts{MaxAttempts: s.settings.MatchMaxAttempts}, nil); err != nil {
		return (*httperror.HTTPError)(err)
	}

	return nil
}

func (s *matchingService) analyze(ctx context.Context, job entity.Job) error {
	result, err := s.analyzer.AnalyzeJD(ctx, job.Title, job.JdText)
	if err != nil {
		if wait, limited := llm.IsRateLimited(err); limited {
			return &ErrRateLimited{Wait: wait}
		}
		return err
	}

	analysis := entity.JDAnalysis{
		JdHash: job.JdHash, RoleCategory: result.RoleCategory, MustHaveSkills: result.MustHaveSkills,
		NiceToHaveSkills: result.NiceToHaveSkills, Seniority: result.Seniority, Domain: result.Domain,
		ExperienceMinYears: result.ExperienceMinYears, ExperienceMaxYears: result.ExperienceMaxYears,
		Provider: result.Provider, Model: result.Model,
	}
	analysis.ID = entity.NewID()

	if s.analyzer.CanEmbed() {
		vector, embedErr := s.analyzer.Embed(ctx, job.Title+"\n\n"+job.JdText)
		if embedErr != nil {
			logger.GetLogger().WarnCtx(ctx, "embedding job %s failed, scoring without similarity: %v", job.ID, embedErr)
		} else {
			v := pgvector.NewVector(vector)
			analysis.Embedding = &v
		}
	}

	if appErr := s.repo.JDAnalysisRepository.Upsert(ctx, analysis, nil); appErr != nil {
		return (*httperror.HTTPError)(appErr)
	}

	logger.GetLogger().InfoCtx(ctx, "analysed job %s with %s: %s, %d must-have skills",
		job.ID, analysis.Provider, analysis.RoleCategory, len(analysis.MustHaveSkills))

	return nil
}

// IsRateLimited lets the worker turn the error into a River snooze.
func IsRateLimited(err error) (time.Duration, bool) {
	var rl *ErrRateLimited
	if errors.As(err, &rl) {
		return rl.Wait, true
	}

	return 0, false
}

func waitingStates() []rivertype.JobState {
	return []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}
}

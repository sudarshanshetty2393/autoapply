// Package maintenance is the daily cleanup job: it deletes data nobody needs any more.
package maintenance

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
)

// Settings come from CLEANUP_* env settings.
type Settings struct {
	SessionKeep      time.Duration
	NotificationKeep time.Duration
	TokenKeep        time.Duration
	ClosedJobKeep    time.Duration
	JobDeleteBatch   int
	// SkipKeep: skip records not updated for this long go; TitleSkipSamples title skips are kept per user as
	// examples; SkipCountKeep: daily title-skip counts go after this
	SkipKeep         time.Duration
	TitleSkipSamples int
	SkipCountKeep    time.Duration
	// TrimBatch: job texts stored before filler was stripped at crawl time are stripped this many per run
	TrimBatch int
	// UsageKeep: credits spent go after this
	UsageKeep time.Duration
	// TailoredKeep: a tailored resume of a match that was rejected, stopped or expired is deleted after this
	TailoredKeep  time.Duration
	TailoredBatch int
	// ExpiredMatchKeep: matches of closed jobs the user never acted on go after this (and then the jobs can)
	ExpiredMatchKeep time.Duration
	// PeopleKeep: people found at a company go after this
	PeopleKeep time.Duration
}

// Result counts what one cleanup run removed.
type Result struct {
	Sessions      int64
	Notifications int64
	Tokens        int64
	LinkCodes     int64
	QueueItems    int64
	Matches       int64
	Jobs          int64
	Analyses      int64
	Skips         int64
	Usage         int64
	Searches      int64
	Tailored      int
	TrimmedTexts  int
}

type MaintenanceService interface {
	Cleanup(ctx context.Context) (Result, httperror.AppError)
}

// FileDeleter removes stored files.
type FileDeleter interface {
	Delete(ctx context.Context, key string) httperror.AppError
}

type maintenanceService struct {
	repo     repository.Repository
	files    FileDeleter
	settings Settings
	now      func() time.Time
}

func NewMaintenanceService(repo repository.Repository, files FileDeleter, settings Settings) MaintenanceService {
	return &maintenanceService{repo: repo, files: files, settings: settings, now: time.Now}
}

// Cleanup removes ended sessions, old alert logs, ended extension tokens and expired link
// codes, and expires Continue-later items of closed jobs. Finished River jobs are removed by
// River itself (WORKER_COMPLETEDJOBSKEEPHR).
func (s *maintenanceService) Cleanup(ctx context.Context) (Result, httperror.AppError) {
	now := s.now()

	var (
		result Result
		err    httperror.AppError
	)

	if result.Sessions, err = s.repo.SessionRepository.DeleteEndedBefore(ctx, now.Add(-s.settings.SessionKeep), nil); err != nil {
		return result, err
	}

	notificationsBefore := now.Add(-s.settings.NotificationKeep)
	if result.Notifications, err = s.repo.NotificationRepository.DeleteCreatedBefore(ctx, notificationsBefore, nil); err != nil {
		return result, err
	}

	if result.Tokens, err = s.repo.ExtensionTokenRepository.PurgeEndedBefore(ctx, now.Add(-s.settings.TokenKeep), nil); err != nil {
		return result, err
	}

	if result.LinkCodes, err = s.repo.NotificationSettingsRepository.ClearExpiredLinkCodes(ctx, now, nil); err != nil {
		return result, err
	}

	if result.QueueItems, err = s.repo.ManualApplyRepository.ExpireForClosedJobs(ctx, now, nil); err != nil {
		return result, err
	}

	if s.settings.ExpiredMatchKeep > 0 {
		if result.Matches, err = s.inBatches(func(batch int) (int64, httperror.AppError) {
			return s.repo.UserJobMatchRepository.DeleteExpired(ctx, now.Add(-s.settings.ExpiredMatchKeep), batch, nil)
		}); err != nil {
			return result, err
		}
	}

	closedBefore := now.Add(-s.settings.ClosedJobKeep)
	if result.Jobs, err = s.inBatches(func(batch int) (int64, httperror.AppError) {
		return s.repo.JobRepository.DeleteClosedUnused(ctx, closedBefore, batch, nil)
	}); err != nil {
		return result, err
	}

	if result.Analyses, err = s.repo.JDAnalysisRepository.DeleteUnused(ctx, nil); err != nil {
		return result, err
	}

	result.Skips, err = s.repo.SkippedJobRepository.Prune(ctx, now.Add(-s.settings.SkipKeep), string(skipstageenum.TITLE),
		s.settings.TitleSkipSamples, now.Add(-s.settings.SkipCountKeep), nil)
	if err != nil {
		return result, err
	}

	if result.Usage, err = s.repo.PlanRepository.DeleteBefore(ctx, now.Add(-s.settings.UsageKeep), nil); err != nil {
		return result, err
	}

	if s.settings.PeopleKeep > 0 {
		if result.Searches, err = s.repo.ReferralRepository.DeleteSearchesBefore(ctx, now.Add(-s.settings.PeopleKeep), nil); err != nil {
			return result, err
		}
	}

	if result.Tailored, err = s.sweepTailored(ctx, now.Add(-s.settings.TailoredKeep)); err != nil {
		return result, err
	}

	if s.settings.TrimBatch > 0 {
		if result.TrimmedTexts, err = s.repo.JobRepository.TrimTexts(ctx, s.settings.TrimBatch, source.StripFiller, nil); err != nil {
			return result, err
		}
	}

	logger.GetLogger().InfoCtx(ctx, "cleanup: %d sessions, %d notifications, %d extension tokens, %d link codes removed; "+
		"%d queue items expired; %d expired matches, %d closed jobs, %d unused job readings, %d skip records, %d old credits, "+
		"%d people searches and %d unused tailored resumes deleted; %d job texts trimmed",
		result.Sessions, result.Notifications, result.Tokens, result.LinkCodes, result.QueueItems, result.Matches, result.Jobs, result.Analyses,
		result.Skips, result.Usage, result.Searches, result.Tailored, result.TrimmedTexts)

	return result, nil
}

// inBatches deletes a batch at a time so each statement stays short. Closed jobs go once nothing of a user points to
// them, with their skip records; applications keep their own copy of the job.
func (s *maintenanceService) inBatches(remove func(batch int) (int64, httperror.AppError)) (int64, httperror.AppError) {
	batch := max(s.settings.JobDeleteBatch, 1)
	var total int64

	for {
		n, err := remove(batch)
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(batch) {
			return total, nil
		}
	}
}

// sweepTailored deletes the tailored resumes of matches that ended without sending them (rejected, stopped or
// expired) and haven't changed since before the cutoff. Those of applied matches stay: they are what was sent.
func (s *maintenanceService) sweepTailored(ctx context.Context, before time.Time) (int, httperror.AppError) {
	if s.files == nil || s.settings.TailoredBatch <= 0 {
		return 0, nil
	}
	matches, err := s.repo.UserJobMatchRepository.TailoredToSweep(ctx, before, s.settings.TailoredBatch, nil)
	if err != nil {
		return 0, err
	}

	swept := 0
	for _, m := range matches {
		if err := s.repo.UserJobMatchRepository.ClearTailored(ctx, m.UserId, m.ID, nil); err != nil {
			return swept, err
		}
		if err := s.files.Delete(ctx, *m.TailoredKey); err != nil {
			logger.GetLogger().WarnCtx(ctx, "could not delete stored file %s: %s", *m.TailoredKey, err.Message)
		}
		swept++
	}

	return swept, nil
}

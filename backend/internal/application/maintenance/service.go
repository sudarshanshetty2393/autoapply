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
	// UsageKeep: daily feature use counts go after this
	UsageKeep time.Duration
}

// Result counts what one cleanup run removed.
type Result struct {
	Sessions      int64
	Notifications int64
	Tokens        int64
	LinkCodes     int64
	QueueItems    int64
	Jobs          int64
	Analyses      int64
	Skips         int64
	Usage         int64
	TrimmedTexts  int
}

type MaintenanceService interface {
	Cleanup(ctx context.Context) (Result, httperror.AppError)
}

type maintenanceService struct {
	repo     repository.Repository
	settings Settings
	now      func() time.Time
}

func NewMaintenanceService(repo repository.Repository, settings Settings) MaintenanceService {
	return &maintenanceService{repo: repo, settings: settings, now: time.Now}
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

	if result.Jobs, err = s.deleteClosedJobs(ctx, now.Add(-s.settings.ClosedJobKeep)); err != nil {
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

	if result.Usage, err = s.repo.FeatureUsageRepository.DeleteBefore(ctx, now.Add(-s.settings.UsageKeep), nil); err != nil {
		return result, err
	}

	if s.settings.TrimBatch > 0 {
		if result.TrimmedTexts, err = s.repo.JobRepository.TrimTexts(ctx, s.settings.TrimBatch, source.StripFiller, nil); err != nil {
			return result, err
		}
	}

	logger.GetLogger().InfoCtx(ctx, "cleanup: %d sessions, %d notifications, %d extension tokens, %d link codes removed; "+
		"%d queue items expired; %d closed jobs, %d unused job readings, %d skip records and %d usage days deleted; "+
		"%d job texts trimmed",
		result.Sessions, result.Notifications, result.Tokens, result.LinkCodes, result.QueueItems, result.Jobs, result.Analyses,
		result.Skips, result.Usage, result.TrimmedTexts)

	return result, nil
}

// deleteClosedJobs removes jobs closed before the cutoff that nothing of a user points to, a batch at a time so
// each statement stays short. Their skip records go with them; applications keep their own copy of the job.
func (s *maintenanceService) deleteClosedJobs(ctx context.Context, closedBefore time.Time) (int64, httperror.AppError) {
	batch := max(s.settings.JobDeleteBatch, 1)
	var total int64

	for {
		n, err := s.repo.JobRepository.DeleteClosedUnused(ctx, closedBefore, batch, nil)
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(batch) {
			return total, nil
		}
	}
}

// Package maintenance is the daily cleanup job: it deletes data nobody needs any more.
package maintenance

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// Settings come from CLEANUP_* env settings.
type Settings struct {
	SessionKeep      time.Duration
	NotificationKeep time.Duration
	TokenKeep        time.Duration
}

// Result counts what one cleanup run removed.
type Result struct {
	Sessions      int64
	Notifications int64
	Tokens        int64
	LinkCodes     int64
	QueueItems    int64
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

	if result.QueueItems, err = s.repo.ContinueItemRepository.ExpireForClosedJobs(ctx, now, nil); err != nil {
		return result, err
	}

	logger.GetLogger().InfoCtx(ctx, "cleanup: %d sessions, %d notifications, %d extension tokens, %d link codes removed; "+
		"%d queue items expired",
		result.Sessions, result.Notifications, result.Tokens, result.LinkCodes, result.QueueItems)

	return result, nil
}

package apply

import (
	"context"
	"fmt"
	"slices"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queuereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

func (s *applyService) Tick(ctx context.Context) httperror.AppError {
	log := logger.GetLogger()

	if err := s.recoverStale(ctx); err != nil {
		return err
	}

	if expired, err := s.repo.ContinueItemRepository.ExpireForClosedJobs(ctx, s.now(), nil); err != nil {
		return err
	} else if expired > 0 {
		log.InfoCtx(ctx, "expired %d Continue-later items of closed jobs", expired)
	}

	running, err := s.repo.UserControlsRepository.GetAllRunning(ctx, nil)
	if err != nil {
		return err
	}

	for _, c := range running {
		if err := s.ScheduleNext(ctx, c.UserId); err != nil {
			log.ErrorCtx(ctx, "scheduling next application for user %s failed: %s", c.UserId, err.Message)
		}
	}

	return nil
}

func (s *applyService) ScheduleNext(ctx context.Context, userId string) httperror.AppError {
	controls, err := s.controls.GetOrCreate(ctx, userId)
	if err != nil {
		return err
	}

	now := s.now()
	if controls.State != controlstateenum.RUNNING || (controls.NextApplyAt != nil && controls.NextApplyAt.After(now)) {
		return nil
	}

	canRun, err := s.controls.CanRun(ctx, userId)
	if err != nil || !canRun.Allowed {
		return err
	}

	match, err := s.nextMatch(ctx, controls)
	if err != nil || match == nil {
		return err
	}

	at := now.Add(s.gap())
	controls.NextApplyAt = &at

	err = s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.jobQueue.Enqueue(ctx, queue.ApplyJobArgs{UserId: userId, MatchId: match.ID}, &river.InsertOpts{
			Queue:       queue.QueueApply,
			ScheduledAt: at,
			MaxAttempts: s.settings.MaxAttempts,
			UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
		}, tx); err != nil {
			return err
		}
		_, err := s.repo.UserControlsRepository.Save(ctx, controls, tx)
		return err
	})
	if err != nil {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "next application for user %s: match %s at %s", userId, match.ID, at.Format("15:04:05"))

	return nil
}

// nextMatch picks the best queued match, skipping companies at their monthly limit.
// Closed jobs expire and forms that can't be automated go straight to the Continue-later queue.
func (s *applyService) nextMatch(ctx context.Context, controls entity.UserControls) (*entity.UserJobMatch, httperror.AppError) {
	since := s.now().Add(-s.settings.CompanyLimitWindow)
	counts, err := s.repo.ApplyAttemptRepository.CountDoneByCompanySince(ctx, controls.UserId, since, nil)
	if err != nil {
		return nil, err
	}

	var fullCompanies, skipped []string
	for companyId, n := range counts {
		if n >= controls.PerCompanyMonthlyLimit {
			fullCompanies = append(fullCompanies, companyId)
		}
	}

	for range s.settings.UnsupportedPerTick + 1 {
		match, err := s.repo.UserJobMatchRepository.NextQueued(ctx, controls.UserId, fullCompanies, skipped, nil)
		if err != nil || match == nil {
			return nil, err
		}
		skipped = append(skipped, match.ID)

		job, company, err := s.jobAndCompany(ctx, match.JobId, match.CompanyId)
		if err != nil {
			return nil, err
		}

		switch {
		case job == nil || company == nil || job.Status != jobstatusenum.OPEN:
			reason := reasonClosed
			if _, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, match.ID, []matchstatusenum.MatchStatus{matchstatusenum.QUEUED},
				matchstatusenum.EXPIRED, &reason, nil); err != nil {
				return nil, err
			}
		case s.registry.For(*job, *company) == nil:
			if err := s.parkUnsupported(ctx, *match, *job, *company); err != nil {
				return nil, err
			}
		default:
			return match, nil
		}
	}

	return nil, nil
}

func (s *applyService) parkUnsupported(
	ctx context.Context, match entity.UserJobMatch, job entity.Job, company entity.Company,
) httperror.AppError {
	detail := fmt.Sprintf(detailUnsupported, job.ATS)

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		ok, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, match.ID, []matchstatusenum.MatchStatus{matchstatusenum.QUEUED},
			matchstatusenum.BLOCKED, &detail, tx)
		if err != nil || !ok {
			return err
		}
		_, err = s.park(ctx, tx, parkInput{match: match, job: job, reason: queuereasonenum.UNSUPPORTED, detail: detail})
		return err
	})
	if err != nil {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "match %s of user %s needs a manual application (%s at %s)", match.ID, match.UserId, job.ATS, company.Name)

	return nil
}

// recoverStale marks attempts that never finished (the worker died) INTERRUPTED. They are
// never retried automatically: the form may or may not have been sent.
func (s *applyService) recoverStale(ctx context.Context) httperror.AppError {
	stale, err := s.repo.ApplyAttemptRepository.GetStale(ctx, s.now().Add(-s.settings.StaleAfter), nil)
	if err != nil {
		return err
	}

	for _, a := range stale {
		attempt := a
		now := s.now()
		attempt.Status = attemptstatusenum.INTERRUPTED
		attempt.FinishedAt = &now

		var item *entity.ContinueItem

		err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
			if _, err := s.repo.ApplyAttemptRepository.Save(ctx, attempt, tx); err != nil {
				return err
			}

			match, err := s.repo.UserJobMatchRepository.GetById(ctx, attempt.UserId, attempt.MatchId, tx)
			if err != nil || match == nil {
				return err
			}

			detail := detailInterrupted
			if _, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, match.ID,
				[]matchstatusenum.MatchStatus{matchstatusenum.APPLYING}, matchstatusenum.BLOCKED, &detail, tx); err != nil {
				return err
			}

			job := entity.Job{BaseModel: entity.BaseModel{ID: attempt.JobId}, ApplyURL: attempt.FormURL}
			item, err = s.park(ctx, tx, parkInput{
				match: *match, job: job, attemptId: &attempt.ID, reason: queuereasonenum.INTERRUPTED,
				detail: detail, answers: attempt.Answers, screenshotKey: attempt.ScreenshotKey,
			})
			return err
		})
		if err != nil {
			return err
		}

		logger.GetLogger().WarnCtx(ctx, "apply attempt %s for user %s was interrupted; moved to the Continue-later queue",
			attempt.ID, attempt.UserId)
		s.notify(ctx, attempt, item)
	}

	return nil
}

func (s *applyService) jobAndCompany(
	ctx context.Context, jobId string, companyId string,
) (*entity.Job, *entity.Company, httperror.AppError) {
	job, err := s.repo.JobRepository.GetById(ctx, jobId, nil)
	if err != nil {
		return nil, nil, err
	}

	company, err := s.repo.CompanyRepository.GetById(ctx, companyId, nil)
	if err != nil {
		return nil, nil, err
	}

	return job, company, nil
}

// clearNextApply lets the scheduler pick the user's next application.
func (s *applyService) clearNextApply(ctx context.Context, userId string) {
	controls, err := s.repo.UserControlsRepository.GetByUserId(ctx, userId, nil)
	if err != nil || controls == nil || controls.NextApplyAt == nil {
		return
	}

	controls.NextApplyAt = nil
	if _, err := s.repo.UserControlsRepository.Save(ctx, *controls, nil); err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing next apply time for user %s failed: %s", userId, err.Message)
	}
}

func (s *applyService) notify(ctx context.Context, attempt entity.ApplyAttempt, item *entity.ContinueItem) {
	if s.notifier == nil {
		return
	}

	if err := s.notifier.AttemptFinished(ctx, attempt, item); err != nil {
		logger.GetLogger().ErrorCtx(ctx, "notifying user %s about attempt %s failed: %s", attempt.UserId, attempt.ID, err.Message)
	}
}

// scheduledFrom are the match statuses a scheduled attempt may start from.
var scheduledFrom = []matchstatusenum.MatchStatus{matchstatusenum.QUEUED}

// manualFrom are the statuses a user-requested dry run may start from.
var manualFrom = []matchstatusenum.MatchStatus{
	matchstatusenum.REVIEW, matchstatusenum.QUEUED, matchstatusenum.DRY_RUN, matchstatusenum.NEEDS_INPUT,
	matchstatusenum.BLOCKED, matchstatusenum.FAILED,
}

func startableFrom(manual bool) []matchstatusenum.MatchStatus {
	if manual {
		return manualFrom
	}

	return scheduledFrom
}

func canStart(status matchstatusenum.MatchStatus, manual bool) bool {
	return slices.Contains(startableFrom(manual), status)
}

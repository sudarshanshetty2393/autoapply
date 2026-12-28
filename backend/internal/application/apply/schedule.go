package apply

import (
	"context"
	"fmt"
	"slices"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

func (s *applyService) Tick(ctx context.Context) httperror.AppError {
	log := logger.GetLogger()

	if err := s.recoverStale(ctx); err != nil {
		return err
	}

	if err := s.TidyManualList(ctx); err != nil {
		return err
	}

	if err := s.ListByHand(ctx); err != nil {
		return err
	}

	if !s.settings.BotEnabled {
		return nil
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
	if !s.settings.BotEnabled {
		return nil
	}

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
			detail := fmt.Sprintf(detailUnsupported, job.ATS)
			if err := s.parkForHand(ctx, *match, *job, *company, manualreasonenum.NO_HANDLER, detail); err != nil {
				return nil, err
			}
		default:
			byHand, err := s.appliesByHand(ctx, controls.UserId, *company)
			if err != nil {
				return nil, err
			}
			if !byHand {
				return match, nil
			}
			detail := fmt.Sprintf(detailManualCompany, company.Name)
			if err := s.parkForHand(ctx, *match, *job, *company, manualreasonenum.MANUAL_COMPANY, detail); err != nil {
				return nil, err
			}
		}
	}

	return nil, nil
}

// ListByHand moves queued matches the bot won't fill into the Manual apply list for every user, whether their
// switch is on or off: the list only shows jobs, it never applies. Matches the bot can fill wait for the switch.
// With the bot off (APPLY_BOTENABLED) every queued match is listed.
func (s *applyService) ListByHand(ctx context.Context) httperror.AppError {
	appliable := atsenum.Appliable
	if !s.settings.BotEnabled {
		appliable = nil
	}

	matches, err := s.repo.UserJobMatchRepository.QueuedByHand(ctx, appliable, s.settings.ManualParkPerTick, nil)
	if err != nil {
		return err
	}

	listed := 0
	for _, match := range matches {
		job, company, err := s.jobAndCompany(ctx, match.JobId, match.CompanyId)
		if err != nil {
			return err
		}
		if job == nil || company == nil || job.Status != jobstatusenum.OPEN {
			continue // the scheduler expires it when it reaches it
		}

		if !s.settings.BotEnabled {
			if err := s.parkForHand(ctx, match, *job, *company, manualreasonenum.APPROVED, detailApproved); err != nil {
				return err
			}
			listed++
			continue
		}

		reason, detail := manualreasonenum.MANUAL_COMPANY, fmt.Sprintf(detailManualCompany, company.Name)
		if s.registry.For(*job, *company) == nil {
			reason, detail = manualreasonenum.NO_HANDLER, fmt.Sprintf(detailUnsupported, job.ATS)
		} else if byHand, err := s.appliesByHand(ctx, match.UserId, *company); err != nil {
			return err
		} else if !byHand {
			continue
		}

		if err := s.parkForHand(ctx, match, *job, *company, reason, detail); err != nil {
			return err
		}
		listed++
	}

	if listed > 0 {
		logger.GetLogger().InfoCtx(ctx, "manual apply list: %d jobs added for users to apply by hand", listed)
	}

	return nil
}

// ListApproved doesn't wait for the next pass, so an approved job is in the list when the user opens it. A match whose
// tailored resume is still being printed is listed when that is done (the print job calls this too).
func (s *applyService) ListApproved(ctx context.Context, userId string, matchId string) httperror.AppError {
	if s.settings.BotEnabled {
		return nil
	}

	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return err
	}
	if match == nil || match.Status != matchstatusenum.QUEUED ||
		(match.TailoredState != nil && *match.TailoredState == tailorstateenum.PRINTING) {
		return nil
	}

	job, company, err := s.jobAndCompany(ctx, match.JobId, match.CompanyId)
	if err != nil || job == nil || company == nil || job.Status != jobstatusenum.OPEN {
		return err
	}

	return s.parkForHand(ctx, *match, *job, *company, manualreasonenum.APPROVED, detailApproved)
}

// appliesByHand: the user's own setting for the company wins, otherwise the company's apply mode.
func (s *applyService) appliesByHand(ctx context.Context, userId string, company entity.Company) (bool, httperror.AppError) {
	pref, err := s.repo.UserCompanyPrefRepository.Get(ctx, userId, company.ID, nil)
	if err != nil {
		return false, err
	}
	if pref != nil {
		return pref.ApplyMode == companyapplymodeenum.MANUAL, nil
	}

	return company.ApplyMode == companyapplymodeenum.MANUAL, nil
}

// parkForHand moves a queued match the bot won't fill into the Manual apply list (its form is never opened).
func (s *applyService) parkForHand(
	ctx context.Context, match entity.UserJobMatch, job entity.Job, company entity.Company,
	reason manualreasonenum.ManualReason, detail string,
) httperror.AppError {
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		ok, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, match.ID, []matchstatusenum.MatchStatus{matchstatusenum.QUEUED},
			matchstatusenum.BLOCKED, &detail, tx)
		if err != nil || !ok {
			return err
		}
		_, err = s.park(ctx, tx, parkInput{match: match, job: job, companyName: company.Name, reason: reason, detail: detail})
		return err
	})
	if err != nil {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "match %s of user %s goes to the Manual apply list (%s, %s at %s)",
		match.ID, match.UserId, reason, job.ATS, company.Name)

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

		var item *entity.ManualApplyItem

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
				match: *match, job: job, attemptId: &attempt.ID, reason: manualreasonenum.INTERRUPTED,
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

func (s *applyService) notify(ctx context.Context, attempt entity.ApplyAttempt, item *entity.ManualApplyItem) {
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

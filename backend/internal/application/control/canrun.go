package control

import (
	"context"
	"fmt"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// CanRun decides whether the worker may apply for this user right now. It is asked
// before every application; the reason is shown on GET /controls.
func (s *controlService) CanRun(ctx context.Context, userId string) (CanRunResult, httperror.AppError) {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return CanRunResult{}, err
	}

	now := s.now()

	if blocked, reason, err := s.checkState(ctx, &controls, now); err != nil || blocked {
		return CanRunResult{Reason: reason}, err
	}

	setup, err := s.setupProblem(ctx, userId)
	if err != nil || setup != "" {
		return CanRunResult{Reason: setup}, err
	}

	if !inActiveHours(controls, now) {
		return CanRunResult{Reason: fmt.Sprintf(ReasonOutsideHours, controls.ActiveHoursStart, controls.ActiveHoursEnd, controls.Timezone)}, nil
	}

	usage, err := s.usageFor(ctx, controls)
	if err != nil {
		return CanRunResult{}, err
	}

	if controls.AutoStopAfterTotal != nil && usage.AppliedTotal >= int64(*controls.AutoStopAfterTotal) {
		reason := fmt.Sprintf(ReasonAutoStopTotal, *controls.AutoStopAfterTotal)
		if err := s.StopWithReason(ctx, userId, reason); err != nil {
			return CanRunResult{}, err
		}
		return CanRunResult{Reason: reason}, nil
	}

	if usage.AppliedToday >= int64(controls.DailyLimit) {
		return CanRunResult{Reason: fmt.Sprintf(ReasonDailyLimit, usage.AppliedToday, controls.DailyLimit)}, nil
	}

	if usage.AppliedThisHour >= int64(controls.MaxPerHour) {
		return CanRunResult{Reason: fmt.Sprintf(ReasonHourlyLimit, usage.AppliedThisHour, controls.MaxPerHour)}, nil
	}

	return CanRunResult{Allowed: true, Reason: ReasonReady}, nil
}

// checkState handles STOPPED and PAUSED; a pause whose end has passed switches back to RUNNING.
func (s *controlService) checkState(ctx context.Context, controls *entity.UserControls, now time.Time) (bool, string, httperror.AppError) {
	switch controls.State {
	case controlstateenum.STOPPED:
		reason := ReasonStopped
		if controls.StateReason != nil {
			reason = ReasonStopped + ": " + *controls.StateReason
		}
		return true, reason, nil
	case controlstateenum.PAUSED:
		if controls.PauseUntil == nil {
			return true, ReasonPaused, nil
		}
		if now.Before(*controls.PauseUntil) {
			return true, fmt.Sprintf(ReasonPausedUntil, controls.PauseUntil.In(location(*controls)).Format("2006-01-02 15:04")), nil
		}

		controls.State = controlstateenum.RUNNING
		controls.PauseUntil = nil
		if _, err := s.controlsRepo.Save(ctx, *controls, nil); err != nil {
			return true, "", err
		}
		logger.GetLogger().InfoCtx(ctx, "pause ended for user %s; running again", controls.UserId)
	}

	return false, "", nil
}

// CheckSetup returns why applying can't start yet (missing resume or profile basics), or "".
func (s *controlService) CheckSetup(ctx context.Context, userId string) (string, httperror.AppError) {
	return s.setupProblem(ctx, userId)
}

// setupProblem returns why applying can't start yet (missing resume or profile basics), or "".
func (s *controlService) setupProblem(ctx context.Context, userId string) (string, httperror.AppError) {
	var (
		resumes []entity.Resume
		profile *entity.Profile
		p       common.Parallel
	)
	p.Go(func() (err httperror.AppError) {
		resumes, err = s.resumeRepo.GetUsableByUserId(ctx, userId, nil)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		profile, err = s.profileRepo.GetByUserId(ctx, userId, nil)
		return err
	})
	if err := p.Wait(); err != nil {
		return "", err
	}

	if len(resumes) == 0 {
		return ReasonNoResume, nil
	}

	if profile == nil || empty(profile.FullName) || empty(profile.ContactEmail) || empty(profile.PhoneNumber) {
		return ReasonNoProfile, nil
	}

	return "", nil
}

func (s *controlService) usageFor(ctx context.Context, c entity.UserControls) (UsageResponse, httperror.AppError) {
	if s.usage == nil {
		return UsageResponse{}, nil
	}

	now := s.now()
	local := now.In(location(c))
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())

	var (
		u UsageResponse
		p common.Parallel
	)
	p.Go(func() (err httperror.AppError) {
		u.AppliedToday, err = s.usage.CountApplicationsSince(ctx, c.UserId, midnight)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		u.AppliedThisHour, err = s.usage.CountApplicationsSince(ctx, c.UserId, now.Add(-time.Hour))
		return err
	})
	p.Go(func() (err httperror.AppError) {
		u.AppliedTotal, err = s.usage.CountApplicationsTotal(ctx, c.UserId)
		return err
	})

	return u, p.Wait()
}

// inActiveHours supports windows that cross midnight (e.g. 22:00–02:00).
func inActiveHours(c entity.UserControls, now time.Time) bool {
	start, errStart := time.Parse(hourMinuteLayout, c.ActiveHoursStart)
	end, errEnd := time.Parse(hourMinuteLayout, c.ActiveHoursEnd)
	if errStart != nil || errEnd != nil {
		return false
	}

	local := now.In(location(c))
	minute := local.Hour()*minutesPerHour + local.Minute()
	startMin := start.Hour()*minutesPerHour + start.Minute()
	endMin := end.Hour()*minutesPerHour + end.Minute()

	if startMin < endMin {
		return minute >= startMin && minute < endMin
	}

	return minute >= startMin || minute < endMin
}

func location(c entity.UserControls) *time.Location {
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.UTC
	}

	return loc
}

func empty(v *string) bool {
	return v == nil || *v == ""
}

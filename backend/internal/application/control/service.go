package control

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type ControlService interface {
	GetControls(ctx context.Context, userId string) (ControlsResponse, httperror.AppError)
	UpdateControls(ctx context.Context, userId string, req UpdateControlsRequest) (ControlsResponse, httperror.AppError)
	Start(ctx context.Context, userId string) (ControlsResponse, httperror.AppError)
	Pause(ctx context.Context, userId string, req PauseRequest) (ControlsResponse, httperror.AppError)
	Stop(ctx context.Context, userId string) (ControlsResponse, httperror.AppError)
	StopWithReason(ctx context.Context, userId string, reason string) httperror.AppError
	PauseWithReason(ctx context.Context, userId string, reason string) httperror.AppError
	CanRun(ctx context.Context, userId string) (CanRunResult, httperror.AppError)
	CheckSetup(ctx context.Context, userId string) (string, httperror.AppError)
	GetOrCreate(ctx context.Context, userId string) (entity.UserControls, httperror.AppError)
}

type controlService struct {
	controlsRepo repository.UserControlsRepository
	resumeRepo   repository.ResumeRepository
	profileRepo  repository.ProfileRepository
	transactor   repository.Transactor
	usage        UsageCounter
	canceller    QueueCanceller
	settings     Settings
	now          func() time.Time
}

func NewControlService(
	controlsRepo repository.UserControlsRepository,
	resumeRepo repository.ResumeRepository,
	profileRepo repository.ProfileRepository,
	transactor repository.Transactor,
	usage UsageCounter,
	canceller QueueCanceller,
	settings Settings,
) ControlService {
	return &controlService{
		controlsRepo: controlsRepo,
		resumeRepo:   resumeRepo,
		profileRepo:  profileRepo,
		transactor:   transactor,
		usage:        usage,
		canceller:    canceller,
		settings:     settings,
		now:          time.Now,
	}
}

func (s *controlService) GetControls(ctx context.Context, userId string) (ControlsResponse, httperror.AppError) {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return ControlsResponse{}, err
	}

	return s.toResponse(ctx, controls)
}

func (s *controlService) UpdateControls(
	ctx context.Context, userId string, req UpdateControlsRequest,
) (ControlsResponse, httperror.AppError) {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return ControlsResponse{}, err
	}

	if err := s.apply(&controls, req); err != nil {
		return ControlsResponse{}, err
	}

	saved, err := s.controlsRepo.Save(ctx, controls, nil)
	if err != nil {
		return ControlsResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s updated controls (dry run %t)", userId, saved.DryRun)

	return s.toResponse(ctx, saved)
}

// Start switches applying on, after checking the setup (resume, profile) is complete.
func (s *controlService) Start(ctx context.Context, userId string) (ControlsResponse, httperror.AppError) {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return ControlsResponse{}, err
	}

	reason, err := s.setupProblem(ctx, userId)
	if err != nil {
		return ControlsResponse{}, err
	}

	if reason != "" {
		return ControlsResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgCannotStartPrefix+reason)
	}

	// starting is only allowed inside the active hours; outside them the user changes the hours first
	if now := s.now(); !inActiveHours(controls, now) {
		msg := fmt.Sprintf(MsgStartOutsideHours, now.In(location(controls)).Format(hourMinuteLayout),
			controls.ActiveHoursStart, controls.ActiveHoursEnd, controls.Timezone)
		return ControlsResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgCannotStartPrefix+msg)
	}

	controls.State = controlstateenum.RUNNING
	controls.PauseUntil = nil
	controls.StateReason = nil

	saved, err := s.controlsRepo.Save(ctx, controls, nil)
	if err != nil {
		return ControlsResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s started applying (dry run %t)", userId, saved.DryRun)

	return s.toResponse(ctx, saved)
}

// Pause keeps the queue; with until, applying resumes by itself at that time.
func (s *controlService) Pause(ctx context.Context, userId string, req PauseRequest) (ControlsResponse, httperror.AppError) {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return ControlsResponse{}, err
	}

	var until *time.Time

	if req.Until != nil && strings.TrimSpace(*req.Until) != "" {
		parsed, err := s.parseUntil(*req.Until, controls.Timezone)
		if err != nil {
			return ControlsResponse{}, err
		}
		until = &parsed
	}

	controls.State = controlstateenum.PAUSED
	controls.PauseUntil = until
	controls.StateReason = nil

	saved, err := s.controlsRepo.Save(ctx, controls, nil)
	if err != nil {
		return ControlsResponse{}, err
	}

	return s.toResponse(ctx, saved)
}

// PauseWithReason pauses applying until the user starts it again (the queue is kept), with the reason shown.
func (s *controlService) PauseWithReason(ctx context.Context, userId string, reason string) httperror.AppError {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return err
	}

	controls.State = controlstateenum.PAUSED
	controls.PauseUntil = nil
	controls.StateReason = &reason

	_, err = s.controlsRepo.Save(ctx, controls, nil)

	return err
}

// Stop switches applying off and cancels every queued application (requirements §3).
func (s *controlService) Stop(ctx context.Context, userId string) (ControlsResponse, httperror.AppError) {
	if err := s.StopWithReason(ctx, userId, ReasonStoppedByUser); err != nil {
		return ControlsResponse{}, err
	}

	return s.GetControls(ctx, userId)
}

func (s *controlService) StopWithReason(ctx context.Context, userId string, reason string) httperror.AppError {
	controls, err := s.GetOrCreate(ctx, userId)
	if err != nil {
		return err
	}

	var cancelled int64

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		controls.State = controlstateenum.STOPPED
		controls.PauseUntil = nil
		controls.StateReason = &reason

		if _, err := s.controlsRepo.Save(ctx, controls, tx); err != nil {
			return err
		}

		if s.canceller == nil {
			return nil
		}

		n, err := s.canceller.CancelQueued(ctx, userId, tx)
		cancelled = n

		return err
	})
	if err != nil {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s stopped (%s); %d queued applications cancelled", userId, reason, cancelled)

	return nil
}

func (s *controlService) GetOrCreate(ctx context.Context, userId string) (entity.UserControls, httperror.AppError) {
	controls, err := s.controlsRepo.GetByUserId(ctx, userId, nil)
	if err != nil {
		return entity.UserControls{}, err
	}

	if controls != nil {
		return *controls, nil
	}

	d := s.settings

	created, err := s.controlsRepo.Save(ctx, entity.UserControls{
		UserId:                 userId,
		State:                  controlstateenum.STOPPED,
		DryRun:                 d.DefaultDryRun,
		DailyLimit:             d.DefaultDailyLimit,
		PerCompanyMonthlyLimit: d.DefaultPerCompanyMonthlyLimit,
		MaxPerHour:             d.DefaultMaxPerHour,
		ActiveHoursStart:       d.DefaultActiveHoursStart,
		ActiveHoursEnd:         d.DefaultActiveHoursEnd,
		Timezone:               d.DefaultTimezone,
	}, nil)
	if err == nil {
		return created, nil
	}
	// a new user's first page asks for them several times at once: another request made them
	if made, getErr := s.controlsRepo.GetByUserId(ctx, userId, nil); getErr == nil && made != nil {
		return *made, nil
	}

	return entity.UserControls{}, err
}

func (s *controlService) apply(c *entity.UserControls, req UpdateControlsRequest) httperror.AppError {
	if req.DryRun != nil {
		c.DryRun = *req.DryRun
	}

	limits := []struct {
		name   string
		value  *int
		target *int
		max    int
	}{
		{"dailyLimit", req.DailyLimit, &c.DailyLimit, s.settings.MaxDailyLimit},
		{"perCompanyMonthlyLimit", req.PerCompanyMonthlyLimit, &c.PerCompanyMonthlyLimit, s.settings.MaxPerCompanyMonthlyLimit},
		{"maxPerHour", req.MaxPerHour, &c.MaxPerHour, s.settings.MaxPerHourLimit},
	}

	for _, l := range limits {
		if l.value == nil {
			continue
		}
		if *l.value < 1 || *l.value > l.max {
			return badRequest(fmt.Sprintf("%s must be between 1 and %d", l.name, l.max))
		}
		*l.target = *l.value
	}

	if err := s.applyHours(c, req); err != nil {
		return err
	}

	if req.AutoStopAfterTotal != nil {
		switch {
		case *req.AutoStopAfterTotal < 0:
			return badRequest("autoStopAfterTotal must be 0 (off) or more")
		case *req.AutoStopAfterTotal == 0:
			c.AutoStopAfterTotal = nil
		default:
			c.AutoStopAfterTotal = req.AutoStopAfterTotal
		}
	}

	if req.AutoStopOnOffer != nil {
		c.AutoStopOnOffer = *req.AutoStopOnOffer
	}

	return nil
}

func (s *controlService) applyHours(c *entity.UserControls, req UpdateControlsRequest) httperror.AppError {
	for _, h := range []struct {
		name   string
		value  *string
		target *string
	}{{"activeHoursStart", req.ActiveHoursStart, &c.ActiveHoursStart}, {"activeHoursEnd", req.ActiveHoursEnd, &c.ActiveHoursEnd}} {
		if h.value == nil {
			continue
		}
		if _, err := time.Parse(hourMinuteLayout, *h.value); err != nil {
			return badRequest(h.name + " must be a time like 09:00")
		}
		*h.target = *h.value
	}

	if c.ActiveHoursStart == c.ActiveHoursEnd {
		return badRequest("activeHoursStart and activeHoursEnd must differ")
	}

	if req.Timezone != nil {
		if _, err := time.LoadLocation(*req.Timezone); err != nil || *req.Timezone == "" {
			return badRequest("timezone must be an IANA name like Asia/Kolkata")
		}
		c.Timezone = *req.Timezone
	}

	return nil
}

func (s *controlService) parseUntil(raw string, timezone string) (time.Time, httperror.AppError) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.UTC
	}

	until, parseErr := time.Parse(time.RFC3339, raw)
	if parseErr != nil {
		until, parseErr = time.ParseInLocation(dateLayout, raw, location)
	}

	if parseErr != nil {
		return time.Time{}, badRequest(MsgPauseFormat)
	}

	if !until.After(s.now()) {
		return time.Time{}, badRequest(MsgPauseInPast)
	}

	return until, nil
}

func (s *controlService) toResponse(ctx context.Context, c entity.UserControls) (ControlsResponse, httperror.AppError) {
	var (
		usage  UsageResponse
		canRun CanRunResult
		p      common.Parallel
	)
	p.Go(func() (err httperror.AppError) { usage, err = s.usageFor(ctx, c); return })
	p.Go(func() (err httperror.AppError) { canRun, err = s.CanRun(ctx, c.UserId); return })
	if err := p.Wait(); err != nil {
		return ControlsResponse{}, err
	}

	// CanRun may have ended a pause or stopped the bot: show the state as it is now
	latest, err := s.controlsRepo.GetByUserId(ctx, c.UserId, nil)
	if err == nil && latest != nil {
		c = *latest
	}

	return ControlsResponse{
		State:                  c.State,
		PauseUntil:             c.PauseUntil,
		StateReason:            c.StateReason,
		DryRun:                 c.DryRun,
		DailyLimit:             c.DailyLimit,
		PerCompanyMonthlyLimit: c.PerCompanyMonthlyLimit,
		MaxPerHour:             c.MaxPerHour,
		ActiveHoursStart:       c.ActiveHoursStart,
		ActiveHoursEnd:         c.ActiveHoursEnd,
		Timezone:               c.Timezone,
		AutoStopAfterTotal:     c.AutoStopAfterTotal,
		AutoStopOnOffer:        c.AutoStopOnOffer,
		InActiveHours:          inActiveHours(c, s.now()),
		Usage:                  usage,
		CanRun:                 canRun,
		SubmitEnabled:          s.settings.SubmitEnabled,
	}, nil
}

func badRequest(message string) httperror.AppError {
	return httperror.NewHTTPError(httperror.BAD_REQUEST, message)
}

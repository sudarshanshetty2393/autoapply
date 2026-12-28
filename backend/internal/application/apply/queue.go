package apply

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

func (s *applyService) ListUpcoming(ctx context.Context, userId string) (UpcomingResponse, httperror.AppError) {
	controls, err := s.controls.GetOrCreate(ctx, userId)
	if err != nil {
		return UpcomingResponse{}, err
	}

	canRun, err := s.controls.CanRun(ctx, userId)
	if err != nil {
		return UpcomingResponse{}, err
	}

	rows, total, err := s.repo.UserJobMatchRepository.List(ctx, repository.MatchFilter{
		UserId: userId, Statuses: []matchstatusenum.MatchStatus{matchstatusenum.QUEUED}, Limit: s.settings.MaxListItems,
	}, nil)
	if err != nil {
		return UpcomingResponse{}, err
	}

	resp := UpcomingResponse{
		NextApplyAt: controls.NextApplyAt, DryRun: controls.DryRun, SubmitEnabled: s.settings.SubmitEnabled, CanRun: canRun,
		Items: make([]UpcomingItem, 0, len(rows)), Total: total,
	}
	for _, r := range rows {
		resp.Items = append(resp.Items, UpcomingItem{
			MatchId: r.ID, JobId: r.JobId, JobTitle: r.JobTitle, Company: r.CompanyName, Score: r.Score, Tier: r.Tier,
			ResumeName: r.ResumeName, ApplyURL: r.ApplyURL, PostedAt: r.JobPostedAt,
		})
	}

	return resp, nil
}

// QueueDryRun asks the worker to fill one form now without submitting (to test handlers).
func (s *applyService) QueueDryRun(ctx context.Context, userId string, matchId string) (DryRunResponse, httperror.AppError) {
	if !s.settings.BotEnabled {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgBotOff)
	}

	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return DryRunResponse{}, err
	}
	if match == nil {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	switch {
	case match.Status == matchstatusenum.APPLYING:
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgMatchBusy)
	case match.Status == matchstatusenum.APPLIED:
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgAlreadyApplied)
	case !canStart(match.Status, true):
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, "a "+string(match.Status)+" match can't be dry-run")
	}

	if problem, err := s.controls.CheckSetup(ctx, userId); err != nil {
		return DryRunResponse{}, err
	} else if problem != "" {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, problem)
	}

	err = s.jobQueue.Enqueue(ctx, queue.ApplyNowArgs{UserId: userId, MatchId: matchId}, &river.InsertOpts{
		Queue: queue.QueueApply, MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
	}, nil)
	if err != nil {
		return DryRunResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s queued a dry run of match %s", userId, matchId)

	return DryRunResponse{Message: MsgDryRunQueued, MatchId: matchId}, nil
}

// QueueSubmit asks the worker to submit one job for real: the user's "Submit for real" after a dry run that
// filled the whole form. It works with dry run on, but only when the server allows real submission and the
// job's form handler can submit.
func (s *applyService) QueueSubmit(ctx context.Context, userId string, matchId string) (DryRunResponse, httperror.AppError) {
	if !s.settings.BotEnabled {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgBotOff)
	}
	if !s.settings.SubmitEnabled {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgSubmitOff)
	}

	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return DryRunResponse{}, err
	}
	if match == nil {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	switch match.Status {
	case matchstatusenum.APPLYING:
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgMatchBusy)
	case matchstatusenum.APPLIED:
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgAlreadyApplied)
	case matchstatusenum.DRY_RUN:
	default:
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgSubmitNeedsDryRun)
	}

	last, err := s.repo.ApplyAttemptRepository.LatestForMatch(ctx, userId, matchId, nil)
	if err != nil {
		return DryRunResponse{}, err
	}
	if last == nil || last.Status != attemptstatusenum.DONE || !last.IsDryRun {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgSubmitNeedsDryRun)
	}

	job, company, err := s.jobAndCompany(ctx, match.JobId, match.CompanyId)
	if err != nil {
		return DryRunResponse{}, err
	}
	if job == nil || company == nil {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, reasonClosed)
	}
	if handler := s.registry.For(*job, *company); handler == nil || !handler.SupportsSubmit() {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgSubmitNoHandler)
	}

	if problem, err := s.controls.CheckSetup(ctx, userId); err != nil {
		return DryRunResponse{}, err
	} else if problem != "" {
		return DryRunResponse{}, httperror.NewHTTPError(httperror.CONFLICT, problem)
	}

	err = s.jobQueue.Enqueue(ctx, queue.ApplyNowArgs{UserId: userId, MatchId: matchId, Submit: true}, &river.InsertOpts{
		Queue: queue.QueueApply, MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
	}, nil)
	if err != nil {
		return DryRunResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s asked to submit match %s for real", userId, matchId)

	return DryRunResponse{Message: MsgSubmitQueued, MatchId: matchId}, nil
}

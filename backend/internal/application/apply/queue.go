package apply

import (
	"context"
	"strings"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queueitemstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queuereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// closableFrom are the match statuses a queue item can be completed or dismissed from.
var closableFrom = []matchstatusenum.MatchStatus{
	matchstatusenum.BLOCKED, matchstatusenum.NEEDS_INPUT, matchstatusenum.FAILED, matchstatusenum.QUEUED,
	matchstatusenum.REVIEW, matchstatusenum.DRY_RUN,
}

// parkInput is everything a Continue-later item keeps (requirements §6.2).
type parkInput struct {
	match         entity.UserJobMatch
	job           entity.Job
	companyName   string
	attemptId     *string
	reason        queuereasonenum.QueueReason
	detail        string
	answers       entity.FilledAnswers
	screenshotKey *string
	missing       []applier.Field
}

// park puts the application in the Continue-later queue (one open item per job).
func (s *applyService) park(ctx context.Context, tx *gorm.DB, in parkInput) (*entity.ContinueItem, httperror.AppError) {
	questionIds, err := s.recordQuestions(ctx, tx, in)
	if err != nil {
		return nil, err
	}

	item, err := s.repo.ContinueItemRepository.GetOpenByJob(ctx, in.match.UserId, in.job.ID, tx)
	if err != nil {
		return nil, err
	}
	if item == nil {
		item = &entity.ContinueItem{UserId: in.match.UserId, JobId: in.job.ID, Status: queueitemstatusenum.OPEN}
	}

	answers := in.answers
	if answers == nil {
		answers = entity.FilledAnswers{}
	}

	item.MatchId, item.CompanyId = in.match.ID, in.match.CompanyId
	item.ResumeId, item.ResumeVersionId = in.match.ResumeId, in.match.ResumeVersionId
	item.AttemptId, item.Reason, item.Detail = in.attemptId, in.reason, in.detail
	item.ApplyURL, item.Answers, item.ScreenshotKey, item.QuestionIds = in.job.ApplyURL, answers, in.screenshotKey, questionIds

	saved, err := s.repo.ContinueItemRepository.Save(ctx, *item, tx)
	if err != nil {
		return nil, err
	}

	return &saved, nil
}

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

func (s *applyService) ListQueue(ctx context.Context, userId string, req ListQueueRequest) (QueueListResponse, httperror.AppError) {
	filter := repository.ContinueItemFilter{UserId: userId}

	if raw := strings.ToUpper(strings.TrimSpace(req.Status)); raw != "" {
		status, ok := queueitemstatusenum.QueueItemStatusEnumMap[raw]
		if !ok {
			return QueueListResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidQueueStatus)
		}
		filter.Status = status
	}

	if raw := strings.ToUpper(strings.TrimSpace(req.Reason)); raw != "" {
		reason, ok := queuereasonenum.QueueReasonEnumMap[raw]
		if !ok {
			return QueueListResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidQueueReason)
		}
		filter.Reason = reason
	}

	page, size := pageOf(req.Page, req.PageSize)
	filter.Limit, filter.Offset = size, (page-1)*size

	rows, total, err := s.repo.ContinueItemRepository.List(ctx, filter, nil)
	if err != nil {
		return QueueListResponse{}, err
	}

	open, err := s.repo.ContinueItemRepository.CountOpen(ctx, userId, nil)
	if err != nil {
		return QueueListResponse{}, err
	}

	resp := QueueListResponse{Items: make([]QueueItemResponse, 0, len(rows)), Total: total, OpenCount: open, Page: page, PageSize: size}
	for _, r := range rows {
		resp.Items = append(resp.Items, toItemResponse(r))
	}

	return resp, nil
}

func (s *applyService) GetQueueItem(ctx context.Context, userId string, id string) (QueueItemResponse, httperror.AppError) {
	rows, _, err := s.repo.ContinueItemRepository.List(ctx, repository.ContinueItemFilter{UserId: userId, ItemId: id, Limit: 1}, nil)
	if err != nil {
		return QueueItemResponse{}, err
	}
	if len(rows) == 0 {
		return QueueItemResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}

	resp := toItemResponse(rows[0])

	questions, err := s.repo.UnansweredQuestionRepository.GetByIds(ctx, userId, rows[0].QuestionIds, nil)
	if err != nil {
		return QueueItemResponse{}, err
	}

	resp.Questions = make([]QuestionResponse, 0, len(questions))
	for _, q := range questions {
		resp.Questions = append(resp.Questions, toQuestionResponse(q))
	}

	return resp, nil
}

func (s *applyService) GetScreenshot(ctx context.Context, userId string, id string) (storage.FileObject, httperror.AppError) {
	item, err := s.repo.ContinueItemRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return storage.FileObject{}, err
	}
	if item == nil {
		return storage.FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}
	if item.ScreenshotKey == nil {
		return storage.FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoScreenshot)
	}

	return s.files.Get(ctx, *item.ScreenshotKey)
}

// CompleteQueueItem: the user applied by hand, so the match counts as applied.
func (s *applyService) CompleteQueueItem(ctx context.Context, userId string, id string) (QueueItemResponse, httperror.AppError) {
	return s.closeItem(ctx, userId, id, queueitemstatusenum.DONE, matchstatusenum.APPLIED, reasonManualApplied, applicationoriginenum.MANUAL)
}

// DismissQueueItem drops the application; the match is rejected so re-matching leaves it alone.
func (s *applyService) DismissQueueItem(ctx context.Context, userId string, id string) (QueueItemResponse, httperror.AppError) {
	return s.closeItem(ctx, userId, id, queueitemstatusenum.DISMISSED, matchstatusenum.REJECTED, reasonDismissed, "")
}

// closeItem closes an open item; with an origin it also records the application in history.
func (s *applyService) closeItem(
	ctx context.Context, userId string, id string, to queueitemstatusenum.QueueItemStatus, matchTo matchstatusenum.MatchStatus,
	reason string, origin applicationoriginenum.ApplicationOrigin,
) (QueueItemResponse, httperror.AppError) {
	return s.closeItemWith(ctx, userId, id, to, matchTo, reason, origin, nil)
}

func (s *applyService) closeItemWith(
	ctx context.Context, userId string, id string, to queueitemstatusenum.QueueItemStatus, matchTo matchstatusenum.MatchStatus,
	reason string, origin applicationoriginenum.ApplicationOrigin, before func(tx *gorm.DB, item entity.ContinueItem) httperror.AppError,
) (QueueItemResponse, httperror.AppError) {
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		item, err := s.repo.ContinueItemRepository.GetById(ctx, userId, id, tx)
		if err != nil {
			return err
		}
		if item == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
		}
		if item.Status != queueitemstatusenum.OPEN {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgItemNotOpen)
		}

		if before != nil {
			if err := before(tx, *item); err != nil {
				return err
			}
		}

		now := s.now()
		item.Status, item.ResolvedAt = to, &now
		if _, err := s.repo.ContinueItemRepository.Save(ctx, *item, tx); err != nil {
			return err
		}

		if _, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, item.MatchId, closableFrom, matchTo, &reason, tx); err != nil {
			return err
		}

		if origin == "" {
			return nil
		}

		return s.recordManual(ctx, tx, *item, origin)
	})
	if err != nil {
		return QueueItemResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s closed queue item %s as %s", userId, id, to)

	return s.GetQueueItem(ctx, userId, id)
}

// recordManual writes the history entry for an application the user finished outside the bot.
func (s *applyService) recordManual(
	ctx context.Context, tx *gorm.DB, item entity.ContinueItem, origin applicationoriginenum.ApplicationOrigin,
) httperror.AppError {
	if s.recorder == nil {
		return nil
	}

	match, err := s.repo.UserJobMatchRepository.GetById(ctx, item.UserId, item.MatchId, tx)
	if err != nil || match == nil {
		return err
	}

	job, company, err := s.jobAndCompany(ctx, item.JobId, item.CompanyId)
	if err != nil || job == nil || company == nil {
		return err
	}

	_, err = s.recorder.Record(ctx, tx, history.RecordInput{
		Match: *match, Job: *job, Company: *company, AttemptId: nil, Answers: item.Answers, ScreenshotKey: item.ScreenshotKey,
		IsDryRun: false, Origin: origin,
	})

	return err
}

func toItemResponse(r repository.ContinueItemRow) QueueItemResponse {
	answers := []entity.FilledAnswer(r.Answers)
	if answers == nil {
		answers = []entity.FilledAnswer{}
	}

	return QueueItemResponse{
		Id: r.ID, MatchId: r.MatchId, Status: r.Status, Reason: r.Reason, Detail: r.Detail,
		Job:           QueueJob{Id: r.JobId, Title: r.JobTitle, Company: r.CompanyName, ApplyURL: r.ApplyURL},
		Resume:        QueueResume{Id: r.ResumeId, Name: r.ResumeName, VersionId: r.ResumeVersionId, VersionNo: r.VersionNo},
		Answers:       answers,
		HasScreenshot: r.ScreenshotKey != nil,
		CreatedAt:     r.CreatedAt,
		ResolvedAt:    r.ResolvedAt,
	}
}

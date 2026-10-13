package apply

import (
	"context"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// closableFrom are the match statuses a Manual apply item can be marked applied or skipped from.
var closableFrom = []matchstatusenum.MatchStatus{
	matchstatusenum.BLOCKED, matchstatusenum.NEEDS_INPUT, matchstatusenum.FAILED, matchstatusenum.QUEUED,
	matchstatusenum.REVIEW, matchstatusenum.DRY_RUN,
}

// parkInput is everything a Manual apply item keeps.
type parkInput struct {
	match         entity.UserJobMatch
	job           entity.Job
	companyName   string
	attemptId     *string
	reason        manualreasonenum.ManualReason
	detail        string
	answers       entity.FilledAnswers
	screenshotKey *string
	missing       []applier.Field
}

// park puts the job in the Manual apply list. There is one item per user and job: a job that comes back
// (blocked again, or its questions answered and blocked once more) reopens its item instead of adding one.
func (s *applyService) park(ctx context.Context, tx *gorm.DB, in parkInput) (*entity.ManualApplyItem, httperror.AppError) {
	questionIds, err := s.recordQuestions(ctx, tx, in)
	if err != nil {
		return nil, err
	}

	item, err := s.repo.ManualApplyRepository.GetByJob(ctx, in.match.UserId, in.job.ID, tx)
	if err != nil {
		return nil, err
	}
	if item == nil {
		item = &entity.ManualApplyItem{UserId: in.match.UserId, JobId: in.job.ID}
	}

	// some callers only know the job's id (an interrupted attempt): read the rest for the snapshot
	job := in.job
	if job.Title == "" {
		if full, err := s.repo.JobRepository.GetById(ctx, job.ID, tx); err != nil {
			return nil, err
		} else if full != nil {
			job = *full
		}
	}

	answers := in.answers
	if answers == nil {
		answers = entity.FilledAnswers{}
	}
	score, reason := in.match.Score, in.match.Reason

	item.MatchId, item.CompanyId = in.match.ID, in.match.CompanyId
	item.ResumeId, item.ResumeVersionId = in.match.ResumeId, in.match.ResumeVersionId
	item.AttemptId, item.Reason, item.Detail = in.attemptId, in.reason, in.detail
	item.ApplyURL, item.JdSnapshot, item.JobPostedAt = job.ApplyURL, job.JdText, job.PostedAt
	item.MatchScore, item.MatchReason, item.Tier = &score, &reason, in.match.Tier
	item.Answers, item.ScreenshotKey, item.QuestionIds = answers, in.screenshotKey, questionIds
	item.Status, item.SnoozeUntil, item.ResolvedAt = manualstatusenum.PENDING, nil, nil

	saved, err := s.repo.ManualApplyRepository.Save(ctx, *item, tx)
	if err != nil {
		return nil, err
	}

	return &saved, nil
}

// TidyManualList runs on every scheduler pass: closed jobs expire, snoozes end, old items are archived.
func (s *applyService) TidyManualList(ctx context.Context) httperror.AppError {
	log := logger.GetLogger()
	now := s.now()
	repo := s.repo.ManualApplyRepository

	expired, err := repo.ExpireForClosedJobs(ctx, now, nil)
	if err != nil {
		return err
	}

	woke, err := repo.WakeSnoozed(ctx, now, nil)
	if err != nil {
		return err
	}

	archived, err := repo.ArchiveOlderThan(ctx, now.Add(-s.settings.ManualArchiveAfter), now, nil)
	if err != nil {
		return err
	}

	if expired+woke+archived > 0 {
		log.InfoCtx(ctx, "manual apply list: %d expired, %d back from snooze, %d archived", expired, woke, archived)
	}

	return nil
}

func (s *applyService) ListManual(ctx context.Context, userId string, req ListManualRequest) (ManualListResponse, httperror.AppError) {
	filter := repository.ManualApplyFilter{UserId: userId, Statuses: []manualstatusenum.ManualStatus{manualstatusenum.PENDING}}

	if raw := strings.ToUpper(strings.TrimSpace(req.Status)); raw != "" {
		filter.Statuses = nil
		for _, part := range strings.Split(raw, ",") {
			status, ok := manualstatusenum.ManualStatusEnumMap[strings.TrimSpace(part)]
			if !ok {
				return ManualListResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidManualStatus)
			}
			filter.Statuses = append(filter.Statuses, status)
		}
	}

	if raw := strings.ToUpper(strings.TrimSpace(req.Reason)); raw != "" {
		reason, ok := manualreasonenum.ManualReasonEnumMap[raw]
		if !ok {
			return ManualListResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidManualReason)
		}
		filter.Reason = reason
	}

	page, size := pageOf(req.Page, req.PageSize)
	filter.Limit, filter.Offset = size, (page-1)*size

	rows, total, err := s.repo.ManualApplyRepository.List(ctx, filter, nil)
	if err != nil {
		return ManualListResponse{}, err
	}

	pending, err := s.repo.ManualApplyRepository.CountPending(ctx, userId, nil)
	if err != nil {
		return ManualListResponse{}, err
	}

	resp := ManualListResponse{
		Items: make([]ManualItemResponse, 0, len(rows)), Total: total, PendingCount: pending, Page: page, PageSize: size,
	}
	for _, r := range rows {
		resp.Items = append(resp.Items, toItemResponse(r))
	}

	return resp, nil
}

func (s *applyService) GetManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError) {
	rows, _, err := s.repo.ManualApplyRepository.List(ctx, repository.ManualApplyFilter{UserId: userId, ItemId: id, Limit: 1}, nil)
	if err != nil {
		return ManualItemResponse{}, err
	}
	if len(rows) == 0 {
		return ManualItemResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}

	resp := toItemResponse(rows[0])

	questions, err := s.repo.UnansweredQuestionRepository.GetByIds(ctx, userId, rows[0].QuestionIds, nil)
	if err != nil {
		return ManualItemResponse{}, err
	}

	resp.Questions = make([]QuestionResponse, 0, len(questions))
	for _, q := range questions {
		resp.Questions = append(resp.Questions, toQuestionResponse(q))
	}

	return resp, nil
}

// GetManualDetails is what applying by hand needs: the job link, the resume to upload and every value to copy.
func (s *applyService) GetManualDetails(ctx context.Context, userId string, id string) (ManualDetailsResponse, httperror.AppError) {
	item, err := s.GetManualItem(ctx, userId, id)
	if err != nil {
		return ManualDetailsResponse{}, err
	}

	stored, err := s.repo.ManualApplyRepository.GetById(ctx, userId, id, nil)
	if err != nil || stored == nil {
		return ManualDetailsResponse{}, err
	}

	profile, err := s.repo.ProfileRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return ManualDetailsResponse{}, err
	}
	if profile == nil {
		profile = &entity.Profile{}
	}

	bank, err := s.repo.AnswerRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return ManualDetailsResponse{}, err
	}

	resp := ManualDetailsResponse{
		Item: item, ApplyURL: item.Job.ApplyURL, JdSnapshot: stored.JdSnapshot,
		ResumeDownloadURL: manualPathPrefix + id + "/resume", CopyPanel: copyPanel(*profile),
	}

	if version, err := s.repo.ResumeVersionRepository.GetById(ctx, stored.ResumeVersionId, nil); err != nil {
		return ManualDetailsResponse{}, err
	} else if version != nil {
		resp.ResumeFileName = version.FileName
	}

	resp.CopyPanel.Answers = preparedAnswers(item.Answers, bank)

	return resp, nil
}

// copyPanel holds the profile values application forms ask for most, ready to copy.
func copyPanel(p entity.Profile) CopyPanel {
	panel := CopyPanel{
		FullName: p.FullName, Email: p.ContactEmail, LinkedIn: p.LinkedinURL, GitHub: p.GithubURL, Portfolio: p.PortfolioURL,
		CurrentCity: p.CurrentCity, NoticePeriodDays: p.NoticePeriodDays, CurrentCtcLpa: p.CurrentCtcLpa, ExpectedCtcLpa: p.ExpectedCtcLpa,
	}
	if p.PhoneNumber != nil && *p.PhoneNumber != "" {
		phone := *p.PhoneNumber
		if p.PhoneCountryCode != nil && *p.PhoneCountryCode != "" {
			phone = *p.PhoneCountryCode + " " + phone
		}
		panel.Phone = &phone
	}

	return panel
}

// preparedAnswers: what the bot already filled for this form first, then every saved answer not covered by it.
func preparedAnswers(filled []entity.FilledAnswer, bank []entity.Answer) []PreparedAnswer {
	out := make([]PreparedAnswer, 0, len(filled)+len(bank))
	seen := map[string]bool{}

	for _, f := range filled {
		if strings.TrimSpace(f.Value) == "" || f.Source == sourceResume {
			continue
		}
		out = append(out, PreparedAnswer{Label: f.Label, Value: f.Value, Source: f.Source})
		seen[strings.ToLower(strings.TrimSpace(f.Label))] = true
	}

	for _, a := range bank {
		if strings.TrimSpace(a.Value) == "" || seen[strings.ToLower(strings.TrimSpace(a.Question))] {
			continue
		}
		out = append(out, PreparedAnswer{Label: a.Question, Value: a.Value, Source: SourceAnswerBank})
	}

	return out
}

func (s *applyService) GetScreenshot(ctx context.Context, userId string, id string) (storage.FileObject, httperror.AppError) {
	item, err := s.repo.ManualApplyRepository.GetById(ctx, userId, id, nil)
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

// MarkManualApplied: the user applied by hand, so the match counts as applied and goes to history.
func (s *applyService) MarkManualApplied(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError) {
	return s.closeItem(ctx, userId, id, manualstatusenum.APPLIED, matchstatusenum.APPLIED, reasonManualApplied, applicationoriginenum.MANUAL)
}

// SkipManualItem hides the item for good; the match is rejected so re-matching leaves it alone.
func (s *applyService) SkipManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError) {
	return s.closeItem(ctx, userId, id, manualstatusenum.SKIPPED, matchstatusenum.REJECTED, reasonSkipped, "")
}

// SnoozeManualItem hides the item until the start of the user's active hours MANUAL_SNOOZEDAYS from now.
func (s *applyService) SnoozeManualItem(ctx context.Context, userId string, id string) (ManualItemResponse, httperror.AppError) {
	controls, err := s.controls.GetOrCreate(ctx, userId)
	if err != nil {
		return ManualItemResponse{}, err
	}

	until := snoozeEnd(s.now(), controls, s.settings.ManualSnoozeDays)

	err = s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		item, err := s.waitingItem(ctx, tx, userId, id)
		if err != nil {
			return err
		}

		item.Status, item.SnoozeUntil = manualstatusenum.SNOOZED, &until
		_, err = s.repo.ManualApplyRepository.Save(ctx, *item, tx)
		return err
	})
	if err != nil {
		return ManualItemResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s snoozed manual apply item %s until %s", userId, id, until.Format(time.RFC3339))

	return s.GetManualItem(ctx, userId, id)
}

// snoozeEnd is the start of the active hours, days after today in the user's time zone.
func snoozeEnd(now time.Time, c entity.UserControls, days int) time.Time {
	if days < 1 {
		days = 1
	}

	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}

	hour, minute := 9, 0
	if t, err := time.Parse("15:04", c.ActiveHoursStart); err == nil {
		hour, minute = t.Hour(), t.Minute()
	}

	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day()+days, hour, minute, 0, 0, loc)
}

// settleRequeued ends the bot's retry of a job whose questions the user answered (its item is REQUEUED):
// BOT_DONE when the form was finished, PENDING with the reason when the retry failed. Other items are left alone.
func (s *applyService) settleRequeued(
	ctx context.Context, tx *gorm.DB, match entity.UserJobMatch, to manualstatusenum.ManualStatus, detail *string,
) httperror.AppError {
	item, err := s.repo.ManualApplyRepository.GetByJob(ctx, match.UserId, match.JobId, tx)
	if err != nil || item == nil || item.Status != manualstatusenum.REQUEUED {
		return err
	}

	now := s.now()
	item.Status, item.ResolvedAt = to, &now
	if to == manualstatusenum.PENDING {
		item.ResolvedAt, item.Detail = nil, *detail
	}

	_, err = s.repo.ManualApplyRepository.Save(ctx, *item, tx)

	return err
}

// waitingItem loads an item that still needs the user (pending or snoozed).
func (s *applyService) waitingItem(
	ctx context.Context, tx *gorm.DB, userId string, id string,
) (*entity.ManualApplyItem, httperror.AppError) {
	item, err := s.repo.ManualApplyRepository.GetById(ctx, userId, id, tx)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}
	if !slices.Contains(manualstatusenum.Waiting, item.Status) {
		return nil, httperror.NewHTTPError(httperror.CONFLICT, MsgItemNotOpen)
	}

	return item, nil
}

// closeItem closes a waiting item; with an origin it also records the application in history.
func (s *applyService) closeItem(
	ctx context.Context, userId string, id string, to manualstatusenum.ManualStatus, matchTo matchstatusenum.MatchStatus,
	reason string, origin applicationoriginenum.ApplicationOrigin,
) (ManualItemResponse, httperror.AppError) {
	return s.closeItemWith(ctx, userId, id, to, matchTo, reason, origin, nil)
}

func (s *applyService) closeItemWith(
	ctx context.Context, userId string, id string, to manualstatusenum.ManualStatus, matchTo matchstatusenum.MatchStatus,
	reason string, origin applicationoriginenum.ApplicationOrigin, before func(tx *gorm.DB, item entity.ManualApplyItem) httperror.AppError,
) (ManualItemResponse, httperror.AppError) {
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		item, err := s.waitingItem(ctx, tx, userId, id)
		if err != nil {
			return err
		}

		if before != nil {
			if err := before(tx, *item); err != nil {
				return err
			}
		}

		now := s.now()
		item.Status, item.ResolvedAt, item.SnoozeUntil = to, &now, nil
		if _, err := s.repo.ManualApplyRepository.Save(ctx, *item, tx); err != nil {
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
		return ManualItemResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s closed manual apply item %s as %s", userId, id, to)

	return s.GetManualItem(ctx, userId, id)
}

// recordManual writes the history entry for an application the user finished outside the bot.
func (s *applyService) recordManual(
	ctx context.Context, tx *gorm.DB, item entity.ManualApplyItem, origin applicationoriginenum.ApplicationOrigin,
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

func toItemResponse(r repository.ManualApplyRow) ManualItemResponse {
	answers := []entity.FilledAnswer(r.Answers)
	if answers == nil {
		answers = []entity.FilledAnswer{}
	}

	return ManualItemResponse{
		Id: r.ID, MatchId: r.MatchId, Status: r.Status, Reason: r.Reason, Detail: r.Detail,
		Job:           ManualJob{Id: r.JobId, Title: r.JobTitle, Company: r.CompanyName, ApplyURL: r.ApplyURL, PostedAt: r.JobPostedAt},
		Resume:        ManualResume{Id: r.ResumeId, Name: r.ResumeName, VersionId: r.ResumeVersionId, VersionNo: r.VersionNo},
		MatchScore:    r.MatchScore,
		MatchReason:   r.MatchReason,
		Tier:          r.Tier,
		Answers:       answers,
		HasScreenshot: r.ScreenshotKey != nil,
		SnoozeUntil:   r.SnoozeUntil,
		CreatedAt:     r.CreatedAt,
		ResolvedAt:    r.ResolvedAt,
	}
}

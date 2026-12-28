package notification

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationkindenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const maxOpenQuestions = 1000

// SendDailySummaries runs every NOTIFY_SUMMARYCHECKMINUTES and sends each linked user one
// summary a day, once their local time passes their summary hour.
func (s *notificationService) SendDailySummaries(ctx context.Context) httperror.AppError {
	all, err := s.repo.NotificationSettingsRepository.GetAllWithDailySummary(ctx, nil)
	if err != nil {
		return err
	}

	for _, settings := range all {
		if err := s.sendSummary(ctx, settings); err != nil {
			logger.GetLogger().ErrorCtx(ctx, "daily summary for user %s failed: %s", settings.UserId, err.Message)
		}
	}

	return nil
}

func (s *notificationService) sendSummary(ctx context.Context, settings entity.NotificationSettings) httperror.AppError {
	controls, err := s.repo.UserControlsRepository.GetByUserId(ctx, settings.UserId, nil)
	if err != nil {
		return err
	}

	tz, state := s.settings.DefaultTimezone, "not started"
	if controls != nil {
		tz, state = controls.Timezone, strings.ToLower(string(controls.State))
	}

	loc, loadErr := time.LoadLocation(tz)
	if loadErr != nil {
		loc = time.UTC
	}

	local := s.now().In(loc)
	today := local.Format(dateLayout)
	if local.Hour() < settings.SummaryHour || (settings.LastSummaryDate != nil && *settings.LastSummaryDate == today) {
		return nil
	}

	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	text, err := s.summaryText(ctx, settings.UserId, midnight, state)
	if err != nil {
		return err
	}

	settings.LastSummaryDate = &today

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if _, err := s.repo.NotificationSettingsRepository.Save(ctx, settings, tx); err != nil {
			return err
		}
		return s.queue(ctx, settings.UserId, notificationkindenum.SUMMARY, text, tx)
	})
}

func (s *notificationService) summaryText(ctx context.Context, userId string, since time.Time, state string) (string, httperror.AppError) {
	count := func(dryRun bool) (int64, httperror.AppError) {
		filter := repository.ApplicationFilter{UserId: userId, From: &since, DryRun: &dryRun, Limit: 1}
		_, total, err := s.repo.ApplicationRepository.List(ctx, filter, nil)
		return total, err
	}

	real, err := count(false)
	if err != nil {
		return "", err
	}

	dry, err := count(true)
	if err != nil {
		return "", err
	}

	waiting, err := s.repo.ManualApplyRepository.CountPending(ctx, userId, nil)
	if err != nil {
		return "", err
	}

	questions, err := s.repo.UnansweredQuestionRepository.List(ctx, userId, questionstatusenum.OPEN, maxOpenQuestions, nil)
	if err != nil {
		return "", err
	}

	failed, err := s.repo.ApplyAttemptRepository.CountByStatusSince(ctx, userId, attemptstatusenum.FAILED, since, nil)
	if err != nil {
		return "", err
	}

	matches, err := s.repo.UserJobMatchRepository.CountCreatedSince(ctx, userId, since, nil)
	if err != nil {
		return "", err
	}

	text := fmt.Sprintf(textSummary, real+dry, dry, waiting, len(questions), failed, matches, state)
	if !s.settings.BotEnabled {
		text = fmt.Sprintf(textSummaryByHand, real, waiting, matches)
	}

	top, err := s.topManual(ctx, userId)
	if err != nil {
		return "", err
	}

	return text + top, nil
}

// topManual lists the best pending Manual apply items, highest priority first.
func (s *notificationService) topManual(ctx context.Context, userId string) (string, httperror.AppError) {
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return "", err
	}
	if s.settings.SummaryManualItems < 1 || !access.Has(featureenum.ALERT_DETAILS) {
		return "", nil
	}

	rows, _, err := s.repo.ManualApplyRepository.List(ctx, repository.ManualApplyFilter{
		UserId: userId, Statuses: []manualstatusenum.ManualStatus{manualstatusenum.PENDING}, Limit: s.settings.SummaryManualItems,
	}, nil)
	if err != nil || len(rows) == 0 {
		return "", err
	}

	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, fmt.Sprintf(textManualLine, r.JobTitle, r.CompanyName, r.ApplyURL))
	}

	return fmt.Sprintf(textManualTop, strings.Join(lines, "\n")), nil
}

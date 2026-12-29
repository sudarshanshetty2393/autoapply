package notification

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationkindenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/telegram"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type NotificationService interface {
	GetSettings(ctx context.Context, userId string) (SettingsResponse, httperror.AppError)
	UpdateSettings(ctx context.Context, userId string, req UpdateSettingsRequest) (SettingsResponse, httperror.AppError)
	StartTelegramLink(ctx context.Context, userId string) (LinkResponse, httperror.AppError)
	UnlinkTelegram(ctx context.Context, userId string) (SettingsResponse, httperror.AppError)
	SendTest(ctx context.Context, userId string) (MessageResponse, httperror.AppError)

	// HandleTelegramMessage handles /start <code> and /stop from the bot's chat (worker poller).
	HandleTelegramMessage(ctx context.Context, chatId int64, username string, text string) httperror.AppError
	// AttemptFinished queues an alert about an application attempt (apply.Notifier).
	AttemptFinished(ctx context.Context, attempt entity.ApplyAttempt, item *entity.ManualApplyItem) httperror.AppError
	// CompanySwitchedToManual tells users with waiting jobs that a company now needs applying by hand (apply.Notifier).
	CompanySwitchedToManual(ctx context.Context, userIds []string, company entity.Company) httperror.AppError
	// LiveApplyingPaused tells the user that live applying paused itself and why (apply.Notifier).
	LiveApplyingPaused(ctx context.Context, userId string, reason string) httperror.AppError
	// FollowedJobs queues an alert about new jobs at companies the user follows (discover.Alerts).
	FollowedJobs(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError
	// PlanNote queues a message about the user's own plan or payment (payment.Alerts); it has no switch.
	PlanNote(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError
	// Send delivers one queued notification (notify job). retryAfter > 0 means Telegram asked us to wait.
	Send(ctx context.Context, notificationId string, final bool) (time.Duration, httperror.AppError)
	// SendDailySummaries queues today's summary for users whose summary hour has come.
	SendDailySummaries(ctx context.Context) httperror.AppError
}

type notificationService struct {
	repo     repository.Repository
	jobQueue queue.JobQueue
	telegram telegram.TelegramClient
	plans    plan.Gate
	settings Settings
	now      func() time.Time
}

func NewNotificationService(
	repo repository.Repository, jobQueue queue.JobQueue, telegramClient telegram.TelegramClient, plans plan.Gate,
	settings Settings,
) NotificationService {
	return &notificationService{
		repo:     repo,
		jobQueue: jobQueue,
		telegram: telegramClient,
		plans:    plans,
		settings: settings,
		now:      time.Now,
	}
}

func (s *notificationService) GetSettings(ctx context.Context, userId string) (SettingsResponse, httperror.AppError) {
	settings, err := s.getOrCreate(ctx, userId)
	if err != nil {
		return SettingsResponse{}, err
	}

	return s.toResponse(settings), nil
}

func (s *notificationService) UpdateSettings(
	ctx context.Context, userId string, req UpdateSettingsRequest,
) (SettingsResponse, httperror.AppError) {
	settings, err := s.getOrCreate(ctx, userId)
	if err != nil {
		return SettingsResponse{}, err
	}

	setBool := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	setBool(&settings.DailySummary, req.DailySummary)
	setBool(&settings.OnApplied, req.OnApplied)
	setBool(&settings.OnQueue, req.OnQueue)
	setBool(&settings.OnFailure, req.OnFailure)
	setBool(&settings.OnFollowed, req.OnFollowed)
	if req.SummaryHour != nil {
		settings.SummaryHour = *req.SummaryHour
	}

	saved, err := s.repo.NotificationSettingsRepository.Save(ctx, settings, nil)
	if err != nil {
		return SettingsResponse{}, err
	}

	return s.toResponse(saved), nil
}

// StartTelegramLink makes a one-time code; the user opens t.me/<bot>?start=<code> and the
// worker's poller links the chat when the bot receives "/start <code>".
func (s *notificationService) StartTelegramLink(ctx context.Context, userId string) (LinkResponse, httperror.AppError) {
	if !s.telegram.IsConfigured() || s.telegram.BotUsername() == "" {
		return LinkResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgTelegramOff)
	}

	settings, err := s.getOrCreate(ctx, userId)
	if err != nil {
		return LinkResponse{}, err
	}

	raw := make([]byte, linkCodeBytes)
	if _, randErr := rand.Read(raw); randErr != nil {
		return LinkResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "creating link code failed")
	}

	code := base64.RawURLEncoding.EncodeToString(raw)
	hash := hashCode(code)
	expires := s.now().Add(s.settings.LinkCodeTTL)
	settings.LinkCodeHash, settings.LinkCodeExpiresAt = &hash, &expires

	if _, err := s.repo.NotificationSettingsRepository.Save(ctx, settings, nil); err != nil {
		return LinkResponse{}, err
	}

	return LinkResponse{URL: fmt.Sprintf(linkURLFormat, s.telegram.BotUsername(), code), ExpiresAt: expires}, nil
}

func (s *notificationService) UnlinkTelegram(ctx context.Context, userId string) (SettingsResponse, httperror.AppError) {
	settings, err := s.getOrCreate(ctx, userId)
	if err != nil {
		return SettingsResponse{}, err
	}

	settings.TelegramChatId, settings.TelegramUsername, settings.LinkedAt = nil, nil, nil
	settings.LinkCodeHash, settings.LinkCodeExpiresAt = nil, nil

	saved, err := s.repo.NotificationSettingsRepository.Save(ctx, settings, nil)
	if err != nil {
		return SettingsResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s unlinked Telegram", userId)

	return s.toResponse(saved), nil
}

func (s *notificationService) SendTest(ctx context.Context, userId string) (MessageResponse, httperror.AppError) {
	settings, err := s.getOrCreate(ctx, userId)
	if err != nil {
		return MessageResponse{}, err
	}
	if settings.TelegramChatId == nil {
		return MessageResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNotLinked)
	}

	if err := s.queue(ctx, userId, notificationkindenum.LINKED, textTest, nil); err != nil {
		return MessageResponse{}, err
	}

	return MessageResponse{Message: MsgTestQueued}, nil
}

func (s *notificationService) HandleTelegramMessage(ctx context.Context, chatId int64, username string, text string) httperror.AppError {
	command, arg, _ := strings.Cut(strings.TrimSpace(text), " ")
	command = strings.Split(command, "@")[0] // "/start@AutoApplyBot"

	switch command {
	case commandStart:
		if strings.TrimSpace(arg) == "" {
			return s.reply(ctx, chatId, textStartHelp)
		}
		return s.link(ctx, chatId, username, strings.TrimSpace(arg))
	case commandStop:
		settings, err := s.repo.NotificationSettingsRepository.GetByChatId(ctx, chatId, nil)
		if err != nil {
			return err
		}
		if settings != nil {
			if _, err := s.UnlinkTelegram(ctx, settings.UserId); err != nil {
				return err
			}
		}
		return s.reply(ctx, chatId, textStopped)
	default:
		return s.reply(ctx, chatId, textHelp)
	}
}

func (s *notificationService) link(ctx context.Context, chatId int64, username string, code string) httperror.AppError {
	settings, err := s.repo.NotificationSettingsRepository.GetByLinkCodeHash(ctx, hashCode(code), nil)
	if err != nil {
		return err
	}

	now := s.now()
	if settings == nil || settings.LinkCodeExpiresAt == nil || now.After(*settings.LinkCodeExpiresAt) {
		return s.reply(ctx, chatId, textLinkExpired)
	}

	// a chat belongs to one user: unlink it from anyone else first
	if previous, err := s.repo.NotificationSettingsRepository.GetByChatId(ctx, chatId, nil); err != nil {
		return err
	} else if previous != nil && previous.UserId != settings.UserId {
		if _, err := s.UnlinkTelegram(ctx, previous.UserId); err != nil {
			return err
		}
	}

	settings.TelegramChatId, settings.LinkedAt = &chatId, &now
	settings.LinkCodeHash, settings.LinkCodeExpiresAt = nil, nil
	if username != "" {
		settings.TelegramUsername = &username
	}

	if _, err := s.repo.NotificationSettingsRepository.Save(ctx, *settings, nil); err != nil {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s linked Telegram", settings.UserId)

	return s.reply(ctx, chatId, textLinked)
}

// reply answers in the bot chat right away (no queue: the chat may not be linked yet).
func (s *notificationService) reply(ctx context.Context, chatId int64, text string) httperror.AppError {
	if err := s.telegram.SendMessage(ctx, chatId, text); err != nil {
		logger.GetLogger().WarnCtx(ctx, "replying in Telegram chat failed: %v", err)
	}

	return nil
}

func (s *notificationService) AttemptFinished(
	ctx context.Context, attempt entity.ApplyAttempt, item *entity.ManualApplyItem,
) httperror.AppError {
	settings, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, attempt.UserId, nil)
	if err != nil || settings == nil || settings.TelegramChatId == nil {
		return err
	}

	title, company, err := s.jobNames(ctx, attempt.JobId, attempt.CompanyId)
	if err != nil {
		return err
	}

	switch {
	case item != nil && settings.OnQueue:
		text := fmt.Sprintf(textNeedsYou, title, company, item.Detail)
		if questions, err := s.repo.UnansweredQuestionRepository.GetByIds(ctx, attempt.UserId, item.QuestionIds, nil); err != nil {
			return err
		} else if len(questions) > 0 {
			labels := make([]string, 0, len(questions))
			for _, q := range questions {
				labels = append(labels, q.Label)
			}
			text += fmt.Sprintf(textQuestions, strings.Join(labels, "\n• "))
		}
		return s.queue(ctx, attempt.UserId, notificationkindenum.QUEUE, text, nil)
	case attempt.Status == attemptstatusenum.DONE && settings.OnApplied:
		format := textApplied
		if attempt.IsDryRun {
			format = textDryRunDone
		} else if slices.Contains(attempt.Notes, applier.NoteUnsure) {
			format = textAppliedUnsure
		}
		return s.queue(ctx, attempt.UserId, notificationkindenum.APPLIED, fmt.Sprintf(format, title, company), nil)
	case attempt.Status == attemptstatusenum.FAILED && settings.OnFailure:
		reason := ""
		if attempt.Error != nil {
			reason = truncate(*attempt.Error, maxErrorInMessage)
		}
		return s.queue(ctx, attempt.UserId, notificationkindenum.FAILED, fmt.Sprintf(textFailed, title, company, reason), nil)
	}

	return nil
}

// LiveApplyingPaused tells the user that live applying paused itself and why.
func (s *notificationService) LiveApplyingPaused(ctx context.Context, userId string, reason string) httperror.AppError {
	settings, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, userId, nil)
	if err != nil || settings == nil || settings.TelegramChatId == nil || !settings.OnFailure {
		return err
	}

	return s.queue(ctx, userId, notificationkindenum.FAILED, fmt.Sprintf(textLivePaused, reason), nil)
}

// CompanySwitchedToManual tells each user who had jobs waiting at the company that it now needs applying by hand.
func (s *notificationService) CompanySwitchedToManual(ctx context.Context, userIds []string, company entity.Company) httperror.AppError {
	text := fmt.Sprintf(textManualMode, company.Name, company.ConsecutiveBlocks)

	for _, userId := range userIds {
		settings, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, userId, nil)
		if err != nil {
			return err
		}
		if settings == nil || settings.TelegramChatId == nil || !settings.OnQueue {
			continue
		}
		if err := s.queue(ctx, userId, notificationkindenum.QUEUE, text, nil); err != nil {
			return err
		}
	}

	return nil
}

// queue stores the message and adds a notify job (in tx when given).
func (s *notificationService) FollowedJobs(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError {
	return s.queue(ctx, userId, notificationkindenum.FOLLOWED, text, tx)
}

func (s *notificationService) PlanNote(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError {
	return s.queue(ctx, userId, notificationkindenum.PLAN, text, tx)
}

func (s *notificationService) queue(
	ctx context.Context, userId string, kind notificationkindenum.NotificationKind, text string, tx *gorm.DB,
) httperror.AppError {
	n, err := s.repo.NotificationRepository.Save(ctx, entity.Notification{
		UserId: userId, Channel: channelTelegram, Kind: kind, Text: text, Status: notificationstatusenum.PENDING,
	}, tx)
	if err != nil {
		return err
	}

	return s.jobQueue.Enqueue(ctx, queue.NotifyArgs{NotificationId: n.ID}, &river.InsertOpts{MaxAttempts: s.settings.SendMaxAttempts}, tx)
}

func (s *notificationService) Send(ctx context.Context, notificationId string, final bool) (time.Duration, httperror.AppError) {
	n, err := s.repo.NotificationRepository.GetById(ctx, notificationId, nil)
	if err != nil {
		return 0, err
	}
	if n == nil || n.Status != notificationstatusenum.PENDING {
		return 0, nil
	}

	settings, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, n.UserId, nil)
	if err != nil {
		return 0, err
	}

	if !s.telegram.IsConfigured() || settings == nil || settings.TelegramChatId == nil {
		return 0, s.finish(ctx, *n, notificationstatusenum.SKIPPED, nil)
	}

	sendErr := s.telegram.SendMessage(ctx, *settings.TelegramChatId, n.Text)
	if sendErr == nil {
		return 0, s.finish(ctx, *n, notificationstatusenum.SENT, nil)
	}

	message := sendErr.Error()

	var tgErr *telegram.Error
	if errors.As(sendErr, &tgErr) {
		if tgErr.RetryAfter > 0 {
			return tgErr.RetryAfter, nil
		}
		// 4xx (bot blocked, chat gone): retrying won't help
		if tgErr.Status >= telegramClientErrors && tgErr.Status < 500 {
			return 0, s.finish(ctx, *n, notificationstatusenum.FAILED, &message)
		}
	}

	if final {
		return 0, s.finish(ctx, *n, notificationstatusenum.FAILED, &message)
	}

	return 0, httperror.NewHTTPError(httperror.BAD_GATEWAY, "sending Telegram message failed: "+message)
}

func (s *notificationService) finish(
	ctx context.Context, n entity.Notification, status notificationstatusenum.NotificationStatus, errMessage *string,
) httperror.AppError {
	n.Status, n.Error = status, errMessage
	if status == notificationstatusenum.SENT {
		now := s.now()
		n.SentAt = &now
	}

	_, err := s.repo.NotificationRepository.Save(ctx, n, nil)

	return err
}

func (s *notificationService) getOrCreate(ctx context.Context, userId string) (entity.NotificationSettings, httperror.AppError) {
	existing, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return entity.NotificationSettings{}, err
	}
	if existing != nil {
		return *existing, nil
	}

	return s.repo.NotificationSettingsRepository.Save(ctx, entity.NotificationSettings{
		UserId: userId, DailySummary: s.settings.DefaultDailySummary, SummaryHour: s.settings.DefaultSummaryHour,
		OnApplied: s.settings.DefaultOnApplied, OnQueue: s.settings.DefaultOnQueue, OnFailure: s.settings.DefaultOnFailure,
		OnFollowed: s.settings.DefaultOnFollowed,
	}, nil)
}

func (s *notificationService) jobNames(ctx context.Context, jobId string, companyId string) (string, string, httperror.AppError) {
	title, company := "a job", "a company"

	job, err := s.repo.JobRepository.GetById(ctx, jobId, nil)
	if err != nil {
		return "", "", err
	}
	if job != nil {
		title = job.Title
	}

	c, err := s.repo.CompanyRepository.GetById(ctx, companyId, nil)
	if err != nil {
		return "", "", err
	}
	if c != nil {
		company = c.Name
	}

	return title, company, nil
}

func (s *notificationService) toResponse(settings entity.NotificationSettings) SettingsResponse {
	return SettingsResponse{
		TelegramAvailable: s.telegram.IsConfigured() && s.telegram.BotUsername() != "",
		TelegramLinked:    settings.TelegramChatId != nil, TelegramUsername: settings.TelegramUsername, LinkedAt: settings.LinkedAt,
		DailySummary: settings.DailySummary, SummaryHour: settings.SummaryHour, OnApplied: settings.OnApplied,
		OnQueue: settings.OnQueue, OnFailure: settings.OnFailure, OnFollowed: settings.OnFollowed,
	}
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n] + "…"
}

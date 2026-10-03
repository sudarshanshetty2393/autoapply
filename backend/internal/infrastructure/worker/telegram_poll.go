package worker

import (
	"context"
	"errors"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/telegram"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const pollErrorBackoff = 5 * time.Second

// PollTelegram reads messages sent to the bot (/start <code>, /stop) until ctx ends.
// Only one worker may poll a bot at a time; Telegram rejects a second poller.
func PollTelegram(ctx context.Context, client telegram.TelegramClient, service notification.NotificationService) {
	if !client.IsConfigured() {
		return
	}

	log := logger.GetLogger()
	log.Infof("telegram poller started for @%s", client.BotUsername())

	var offset int64

	for ctx.Err() == nil {
		updates, err := client.GetUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				break
			}

			wait := pollErrorBackoff
			var tgErr *telegram.Error
			if errors.As(err, &tgErr) && tgErr.RetryAfter > 0 {
				wait = tgErr.RetryAfter
			}

			log.WarnCtx(ctx, "telegram poll failed: %v; retrying in %s", err, wait)
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
			continue
		}

		for _, u := range updates {
			offset = u.UpdateId + 1
			if u.Message == nil || u.Message.Text == "" {
				continue
			}

			username := ""
			if u.Message.From != nil {
				username = u.Message.From.Username
			}

			if err := service.HandleTelegramMessage(ctx, u.Message.Chat.Id, username, u.Message.Text); err != nil {
				log.ErrorCtx(ctx, "handling telegram message failed: %s", err.Message)
			}
		}
	}

	log.Infof("telegram poller stopped")
}

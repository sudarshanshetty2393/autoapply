package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

func TestSendAndPoll(t *testing.T) {
	var sent map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/botTOKEN/sendMessage"):
			_ = json.NewDecoder(r.Body).Decode(&sent)
			_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
		case strings.HasSuffix(r.URL.Path, "/botTOKEN/getUpdates"):
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":7,"message":{"text":"/start abc","chat":{"id":42},"from":{"username":"asha"}}}]}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"ok":false,"description":"Too Many Requests","parameters":{"retry_after":3}}`))
		}
	}))
	defer srv.Close()

	c := NewTelegramClient(config.TelegramConfig{BotToken: "TOKEN", BotUsername: "@aa_bot", APIBaseURL: srv.URL, PollTimeoutSeconds: 1, HTTPTimeoutSeconds: 5})

	if err := c.SendMessage(context.Background(), 42, "hi"); err != nil || sent["text"] != "hi" || sent["chat_id"].(float64) != 42 {
		t.Fatalf("send: %v %v", err, sent)
	}

	updates, err := c.GetUpdates(context.Background(), 0)
	if err != nil || len(updates) != 1 || updates[0].Message.Chat.Id != 42 || updates[0].Message.From.Username != "asha" {
		t.Fatalf("updates: %v %+v", err, updates)
	}

	if c.BotUsername() != "aa_bot" {
		t.Fatalf("username %q", c.BotUsername())
	}

	limited := NewTelegramClient(config.TelegramConfig{BotToken: "OTHER", APIBaseURL: srv.URL, HTTPTimeoutSeconds: 5})
	var tgErr *Error
	if err := limited.SendMessage(context.Background(), 1, "x"); !errors.As(err, &tgErr) || tgErr.RetryAfter != 3*time.Second {
		t.Fatalf("rate limit: %v", err)
	}

	if err := NewTelegramClient(config.TelegramConfig{}).SendMessage(context.Background(), 1, "x"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("unconfigured: %v", err)
	}
}

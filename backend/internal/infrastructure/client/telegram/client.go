package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

const maxResponseBytes = 1 << 20

// ErrNotConfigured means TELEGRAM_BOTTOKEN is empty.
var ErrNotConfigured = errors.New("telegram is not configured")

// Update is one incoming bot update (only text messages are used).
type Update struct {
	UpdateId int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

type Message struct {
	Text string `json:"text"`
	Chat Chat   `json:"chat"`
	From *User  `json:"from"`
}

type Chat struct {
	Id int64 `json:"id"`
}

type User struct {
	Username string `json:"username"`
}

// Error is a failed Bot API call; RetryAfter is set on 429.
type Error struct {
	Status     int
	Message    string
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	return fmt.Sprintf("telegram %d: %s", e.Status, e.Message)
}

// TelegramClient talks to the Telegram Bot API.
type TelegramClient interface {
	IsConfigured() bool
	BotUsername() string
	SendMessage(ctx context.Context, chatId int64, text string) error
	// GetUpdates long-polls for new messages after offset.
	GetUpdates(ctx context.Context, offset int64) ([]Update, error)
}

type telegramClient struct {
	cfg    config.TelegramConfig
	client *http.Client
}

func NewTelegramClient(cfg config.TelegramConfig) TelegramClient {
	timeout := time.Duration(cfg.PollTimeoutSeconds+cfg.HTTPTimeoutSeconds) * time.Second

	return &telegramClient{cfg: cfg, client: &http.Client{Timeout: timeout}}
}

func (t *telegramClient) IsConfigured() bool { return t.cfg.BotToken != "" }

func (t *telegramClient) BotUsername() string { return strings.TrimPrefix(t.cfg.BotUsername, "@") }

func (t *telegramClient) SendMessage(ctx context.Context, chatId int64, text string) error {
	return t.call(ctx, "sendMessage", map[string]any{"chat_id": chatId, "text": text, "disable_web_page_preview": true}, nil)
}

func (t *telegramClient) GetUpdates(ctx context.Context, offset int64) ([]Update, error) {
	var updates []Update

	err := t.call(ctx, "getUpdates", map[string]any{
		"offset": offset, "timeout": t.cfg.PollTimeoutSeconds, "allowed_updates": []string{"message"},
	}, &updates)

	return updates, err
}

func (t *telegramClient) call(ctx context.Context, method string, body map[string]any, out any) error {
	if !t.IsConfigured() {
		return ErrNotConfigured
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	url := strings.TrimRight(t.cfg.APIBaseURL, "/") + "/bot" + t.cfg.BotToken + "/" + method

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		// never let the token (part of the URL) reach the logs
		return errors.New(strings.ReplaceAll(err.Error(), t.cfg.BotToken, "***"))
	}
	defer func() { _ = resp.Body.Close() }()

	var envelope struct {
		Ok          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
		Parameters  struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&envelope); err != nil {
		return fmt.Errorf("telegram %s: reading response: %w", method, err)
	}

	if !envelope.Ok {
		return &Error{
			Status: resp.StatusCode, Message: envelope.Description,
			RetryAfter: time.Duration(envelope.Parameters.RetryAfter) * time.Second,
		}
	}

	if out == nil {
		return nil
	}

	return json.Unmarshal(envelope.Result, out)
}

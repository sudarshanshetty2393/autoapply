// Package cashfree talks to the Cashfree payment gateway. The user pays on Cashfree's own page; card and UPI details
// never reach us. Whether an order is paid is always read from here, never taken from the browser or a webhook's body.
package cashfree

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

const (
	liveEnv          = "production"
	sandboxEnv       = "sandbox"
	liveURL          = "https://api.cashfree.com/pg"
	sandboxURL       = "https://sandbox.cashfree.com/pg"
	maxResponseBytes = 1 << 20
	maxErrorBytes    = 300
)

// Order states.
const (
	OrderPaid       = "PAID"
	OrderActive     = "ACTIVE"
	OrderExpired    = "EXPIRED"
	OrderTerminated = "TERMINATED"
)

// States of a payment attempt and of a refund.
const (
	StatusSuccess = "SUCCESS"
	StatusPending = "PENDING"
	// StatusStarted is what an attempt says until the bank or UPI app answers, whatever its name suggests
	StatusStarted = "NOT_ATTEMPTED"
)

// CodeAddress refuses refunds from a server whose address isn't listed in the Cashfree dashboard.
const CodeAddress = "ip_not_whitelisted"

// ErrNotFound means Cashfree doesn't know the order or refund.
var ErrNotFound = errors.New("cashfree: not found")

// Error is a refused call.
type Error struct {
	Status int
	Code   string
	Body   string
}

func (e *Error) Error() string { return fmt.Sprintf("cashfree %d: %s", e.Status, e.Body) }

// NewOrder is what the user is asked to pay.
type NewOrder struct {
	Id         string
	AmountInr  int
	CustomerId string
	Email      string
	Phone      string // 10 digits
	Note       string
	ReturnURL  string
	NotifyURL  string // "" when Cashfree can't reach us (a local server)
	ExpiresAt  time.Time
}

type Order struct {
	Status    string  `json:"order_status"`
	Amount    float64 `json:"order_amount"`
	Currency  string  `json:"order_currency"`
	SessionId string  `json:"payment_session_id"`
}

// Attempt is one try to pay an order.
type Attempt struct {
	Id     json.RawMessage `json:"cf_payment_id"` // a string or a number
	Status string          `json:"payment_status"`
	Group  string          `json:"payment_group"`
}

// PaymentId is the attempt's id without quotes.
func (a Attempt) PaymentId() string { return strings.Trim(string(a.Id), `"`) }

type Refund struct {
	Status string `json:"refund_status"`
	Why    string `json:"status_description"`
}

// Client is the payment provider.
type Client interface {
	Configured() bool
	// Live: real money. Otherwise the test keys are in use
	Live() bool
	// Mode is what the browser's checkout script is told: "production" or "sandbox"
	Mode() string
	CreateOrder(ctx context.Context, o NewOrder) (Order, error)
	Order(ctx context.Context, id string) (Order, error)
	// EndOrder closes an order that isn't paid, so it can't be paid any more
	EndOrder(ctx context.Context, id string) error
	Attempts(ctx context.Context, orderId string) ([]Attempt, error)
	// Refund returns an order's money. Asking again with the same order is the same refund
	Refund(ctx context.Context, orderId string, amountInr int) (Refund, error)
	RefundStatus(ctx context.Context, orderId string) (Refund, error)
	// Signed says whether a webhook was sent by Cashfree
	Signed(timestamp string, body []byte, signature string) bool
}

type client struct {
	cfg     config.CashfreeConfig
	baseURL string
	http    *http.Client
}

func NewClient(cfg config.CashfreeConfig) Client {
	c := &client{cfg: cfg, baseURL: sandboxURL, http: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second}}
	if c.Live() {
		c.baseURL = liveURL
	}

	return c
}

func (c *client) Configured() bool { return c.cfg.AppID != "" && c.cfg.SecretKey != "" }
func (c *client) Live() bool       { return c.cfg.Env == liveEnv }

func (c *client) Mode() string {
	if c.Live() {
		return liveEnv
	}

	return sandboxEnv
}

func (c *client) CreateOrder(ctx context.Context, o NewOrder) (Order, error) {
	meta := map[string]string{"return_url": o.ReturnURL}
	if o.NotifyURL != "" {
		meta["notify_url"] = o.NotifyURL
	}
	var out Order
	err := c.call(ctx, http.MethodPost, "/orders", map[string]any{
		"order_id": o.Id, "order_amount": o.AmountInr, "order_currency": "INR",
		"customer_details":  map[string]string{"customer_id": o.CustomerId, "customer_email": o.Email, "customer_phone": o.Phone},
		"order_meta":        meta,
		"order_expiry_time": o.ExpiresAt.UTC().Format(time.RFC3339),
		"order_note":        o.Note,
	}, &out)
	if err == nil && out.SessionId == "" {
		err = errors.New("cashfree: the order has no payment session")
	}

	return out, err
}

func (c *client) Order(ctx context.Context, id string) (Order, error) {
	var out Order
	return out, c.call(ctx, http.MethodGet, "/orders/"+url.PathEscape(id), nil, &out)
}

func (c *client) EndOrder(ctx context.Context, id string) error {
	var out Order
	return c.call(ctx, http.MethodPatch, "/orders/"+url.PathEscape(id), map[string]string{"order_status": OrderTerminated}, &out)
}

func (c *client) Attempts(ctx context.Context, orderId string) ([]Attempt, error) {
	var out []Attempt
	return out, c.call(ctx, http.MethodGet, "/orders/"+url.PathEscape(orderId)+"/payments", nil, &out)
}

func (c *client) Refund(ctx context.Context, orderId string, amountInr int) (Refund, error) {
	var out Refund
	err := c.call(ctx, http.MethodPost, "/orders/"+url.PathEscape(orderId)+"/refunds",
		map[string]any{"refund_id": orderId, "refund_amount": amountInr}, &out)
	var refused *Error
	if errors.As(err, &refused) { // asked before: that refund's state; otherwise the refusal
		if before, getErr := c.RefundStatus(ctx, orderId); getErr == nil {
			return before, nil
		}
	}

	return out, err
}

func (c *client) RefundStatus(ctx context.Context, orderId string) (Refund, error) {
	var out Refund
	id := url.PathEscape(orderId)

	return out, c.call(ctx, http.MethodGet, "/orders/"+id+"/refunds/"+id, nil, &out)
}

func (c *client) Signed(timestamp string, body []byte, signature string) bool {
	if !c.Configured() || timestamp == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(c.cfg.SecretKey))
	mac.Write([]byte(timestamp))
	mac.Write(body)

	return hmac.Equal([]byte(base64.StdEncoding.EncodeToString(mac.Sum(nil))), []byte(signature))
}

func (c *client) call(ctx context.Context, method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("cashfree: %w", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("cashfree: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-version", c.cfg.APIVersion)
	req.Header.Set("x-client-id", c.cfg.AppID)
	req.Header.Set("x-client-secret", c.cfg.SecretKey)

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cashfree: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("cashfree: %w", err)
	}
	switch {
	case res.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case res.StatusCode >= http.StatusMultipleChoices:
		refused := &Error{Status: res.StatusCode, Body: string(raw[:min(len(raw), maxErrorBytes)])}
		var why struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(raw, &why) == nil {
			refused.Code = why.Code
		}
		return refused
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("cashfree: reading the answer: %w", err)
	}

	return nil
}

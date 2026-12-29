package cashfree

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

func TestCallsAndErrors(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Client-Id") != "id" || r.Header.Get("X-Client-Secret") != "secret" || r.Header.Get("X-Api-Version") != "v" {
			t.Errorf("headers %v", r.Header)
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /orders":
			_ = json.NewDecoder(r.Body).Decode(&got)
			_, _ = w.Write([]byte(`{"order_status":"ACTIVE","payment_session_id":"session_1"}`))
		case "GET /orders/A1/payments":
			_, _ = w.Write([]byte(`[{"cf_payment_id":123,"payment_status":"FAILED"},{"cf_payment_id":"456","payment_status":"SUCCESS","payment_group":"upi"}]`))
		case "POST /orders/A1/refunds":
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"message":"refund already exists"}`))
		case "GET /orders/A1/refunds/A1":
			_, _ = w.Write([]byte(`{"refund_status":"PENDING"}`))
		case "POST /orders/B2/refunds":
			w.WriteHeader(http.StatusBadRequest)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := NewClient(config.CashfreeConfig{AppID: "id", SecretKey: "secret", APIVersion: "v", TimeoutSeconds: 5}).(*client)
	if c.baseURL != sandboxURL || c.Live() {
		t.Fatal("test keys must not reach the live address")
	}
	c.baseURL = srv.URL
	ctx := t.Context()

	o, err := c.CreateOrder(ctx, NewOrder{Id: "A1", AmountInr: 499, CustomerId: "U1", Phone: "9999999999", ReturnURL: "http://x", ExpiresAt: time.Now()})
	if err != nil || o.SessionId != "session_1" || got["order_amount"].(float64) != 499 || got["order_currency"] != "INR" {
		t.Errorf("order %+v %v, sent %v", o, err, got)
	}
	tries, err := c.Attempts(ctx, "A1")
	if err != nil || tries[0].PaymentId() != "123" || tries[1].PaymentId() != "456" {
		t.Errorf("attempts %v %v", tries, err)
	}
	if r, err := c.Refund(ctx, "A1", 499); err != nil || r.Status != StatusPending {
		t.Errorf("a refund asked twice: %+v %v", r, err)
	}
	var refused *Error
	if _, err := c.Refund(ctx, "B2", 499); !errors.As(err, &refused) || refused.Status != http.StatusBadRequest {
		t.Errorf("a refused refund: %v", err)
	}
	if _, err := c.Order(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown order: %v", err)
	}
	if NewClient(config.CashfreeConfig{Env: "production"}).(*client).baseURL != liveURL {
		t.Error("production keys need the live address")
	}
}

func TestSigned(t *testing.T) {
	c := NewClient(config.CashfreeConfig{AppID: "id", SecretKey: "secret"})
	body := []byte(`{"a":1}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write([]byte("1700000000" + `{"a":1}`))
	good := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !c.Signed("1700000000", body, good) {
		t.Error("a real signature was refused")
	}
	if c.Signed("1700000001", body, good) || c.Signed("1700000000", []byte(`{"a":2}`), good) {
		t.Error("a changed event passed")
	}
	if c.Signed("", body, "") || NewClient(config.CashfreeConfig{}).Signed("1", body, "x") {
		t.Error("an empty signature passed")
	}
}

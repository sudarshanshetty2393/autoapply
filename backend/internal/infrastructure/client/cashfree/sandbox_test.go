package cashfree

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

// TestSandbox talks to Cashfree's real test server: CASHFREE_SANDBOX_TEST=1 with test keys in the environment.
func TestSandbox(t *testing.T) {
	cfg := config.CashfreeConfig{
		AppID: os.Getenv("CASHFREE_APPID"), SecretKey: os.Getenv("CASHFREE_SECRETKEY"), Env: sandboxEnv,
		APIVersion: "2025-01-01", TimeoutSeconds: 20,
	}
	if os.Getenv("CASHFREE_SANDBOX_TEST") != "1" || !strings.HasPrefix(cfg.AppID, "TEST") {
		t.Skip("needs CASHFREE_SANDBOX_TEST=1 and test keys")
	}
	c, ctx := NewClient(cfg), t.Context()
	id := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:12]
	made, err := c.CreateOrder(ctx, NewOrder{
		Id: id, AmountInr: 499, CustomerId: "TESTCUSTOMER", Email: "buyer@example.com", Phone: "9999999999",
		Note: "JobStride Pro Plus", ReturnURL: "http://localhost:5173/plans?payment=" + id, ExpiresAt: time.Now().Add(30 * time.Minute),
	})
	if err != nil || made.Status != OrderActive {
		t.Fatalf("order %s: %+v %v", id, made.Status, err)
	}
	o, err := c.Order(ctx, id)
	if err != nil || o.Status != OrderActive || o.Amount != 499 || o.Currency != "INR" {
		t.Errorf("reading it: %s %v %s %v", o.Status, o.Amount, o.Currency, err)
	}
	if tries, err := c.Attempts(ctx, id); err != nil || len(tries) != 0 {
		t.Errorf("attempts: %v %v", tries, err)
	}
	if err := c.EndOrder(ctx, id); err != nil {
		t.Errorf("closing it: %v", err)
	}
	if o, err := c.Order(ctx, id); err != nil || o.Status != OrderTerminated {
		t.Errorf("after closing it: %s %v", o.Status, err)
	}
	if _, err := c.Order(ctx, "NOSUCHORDER1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown order: %v", err)
	}
	if _, err := c.RefundStatus(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Logf("an unknown refund: %v", err)
	}
	var refused *Error
	if _, err := c.Refund(ctx, id, 499); !errors.As(err, &refused) {
		t.Errorf("refunding an unpaid order: %v", err)
	}
}

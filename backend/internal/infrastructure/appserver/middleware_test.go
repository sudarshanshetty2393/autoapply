package appserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/loggerlib"
)

func TestRequestId(t *testing.T) {
	r := gin.New()
	r.Use(RequestIdMiddleware())
	var seen string
	r.GET("/x", func(c *gin.Context) {
		seen, _ = c.Request.Context().Value(loggerlib.RequestIdKey).(string)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(RequestIdHeader, "abc-123")
	r.ServeHTTP(w, req)
	if seen != "abc-123" || w.Header().Get(RequestIdHeader) != "abc-123" {
		t.Fatalf("kept id: ctx %q header %q", seen, w.Header().Get(RequestIdHeader))
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(RequestIdHeader, "bad id with spaces <script>")
	r.ServeHTTP(w, req)
	if seen == "" || seen == "bad id with spaces <script>" || len(seen) != 16 {
		t.Fatalf("unsafe ids are replaced, got %q", seen)
	}
}

func TestRateLimitByIP(t *testing.T) {
	r := gin.New()
	r.Use(RateLimitByIP(config.RateLimitConfig{Enabled: true, PerIPPerMinute: 60, Burst: 3, IdleMinutes: 1}))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	codes := []int{}
	for range 5 {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		r.ServeHTTP(w, req)
		codes = append(codes, w.Code)
		if w.Code == http.StatusTooManyRequests && w.Header().Get("Retry-After") == "" {
			t.Fatal("429 without Retry-After")
		}
	}
	if codes[2] != http.StatusOK || codes[3] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v, want 3 OK then 429", codes)
	}

	// another client has its own bucket
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = "10.0.0.2:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("second client got %d", w.Code)
	}
}

func TestLimiterForgetsIdleClients(t *testing.T) {
	set := newLimiterSet(60, 1, time.Minute)
	now := time.Now()
	set.allow("a", now)
	set.allow("b", now.Add(3*time.Minute))
	if _, ok := set.clients["a"]; ok {
		t.Fatal("idle client should be forgotten")
	}
}

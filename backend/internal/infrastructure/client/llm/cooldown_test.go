package llm

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// countingLLM answers Structured with err (or a valid reading) and counts calls.
type countingLLM struct {
	name  string
	err   error
	calls int
}

func (c *countingLLM) Name() string     { return c.name }
func (c *countingLLM) Configured() bool { return true }
func (c *countingLLM) AnalyzeJD(context.Context, string) (JDAnalysis, error) {
	c.calls++
	if c.err != nil {
		return JDAnalysis{}, c.err
	}
	return JDAnalysis{RoleCategory: RoleBackend, Seniority: SeniorityMid}, nil
}

func (c *countingLLM) MapField(context.Context, string, []string) (string, error) { return "", c.err }

func (c *countingLLM) Structured(context.Context, string, string, map[string]any, any) error {
	c.calls++
	return c.err
}

func groqLimit(body string) error {
	return &statusError{provider: "groq", status: 429, body: body}
}

func TestRateLimitedProviderIsSkippedForItsOwnWait(t *testing.T) {
	groq := &countingLLM{name: "groq", err: groqLimit(`{"error":{"message":"Rate limit reached ... Please try again in 4m47.28s. Need more tokens?"}}`)}
	backup := &countingLLM{name: "backup"}
	r := NewRouter([]LLM{groq, backup}, nil, nil, 25, time.Minute).WithMaxCooldown(time.Hour)

	for range 3 {
		if a, err := r.AnalyzeJD(context.Background(), "Backend Engineer", "Go"); err != nil || a.RoleCategory != RoleBackend {
			t.Fatalf("analysis = %+v, %v", a, err)
		}
	}
	if groq.calls != 1 || backup.calls != 3 {
		t.Errorf("groq asked %d times (want 1, then skipped), backup %d", groq.calls, backup.calls)
	}

	r.cool.mu.Lock()
	left := time.Until(r.cool.until["groq"])
	r.cool.mu.Unlock()
	if left < 4*time.Minute || left > 5*time.Minute {
		t.Errorf("groq skipped for %s, want about 4m47s", left)
	}
}

func TestAllProvidersCoolingWaitsForTheFirstOneFree(t *testing.T) {
	groq := &countingLLM{name: "groq", err: groqLimit("Please try again in 2m0s.")}
	gemini := &countingLLM{name: "gemini", err: &statusError{provider: "gemini", status: 429, retryAfter: 30 * time.Second, body: "quota"}}
	claude := &countingLLM{name: "claude", err: errors.New("claude: status 400: credit balance is too low")}
	r := NewRouter([]LLM{groq, gemini, claude}, nil, nil, 25, time.Minute).WithMaxCooldown(time.Hour)

	_, err := r.AnalyzeJD(context.Background(), "t", "jd")
	wait, limited := IsRateLimited(err)
	if !limited || wait < 25*time.Second || wait > 31*time.Second {
		t.Fatalf("err = %v, wait %s; want rate limited until gemini is free (~30s)", err, wait)
	}

	// asked again at once: the cooling providers are skipped, only the one that wasn't rate limited is tried
	_, _ = r.AnalyzeJD(context.Background(), "t", "jd")
	if groq.calls != 1 || gemini.calls != 1 || claude.calls != 2 {
		t.Errorf("calls groq %d, gemini %d, claude %d; want 1, 1, 2", groq.calls, gemini.calls, claude.calls)
	}
}

func TestCooldownIsCapped(t *testing.T) {
	groq := &countingLLM{name: "groq", err: groqLimit("Please try again in 7h30m0s.")}
	r := NewRouter([]LLM{groq}, nil, nil, 25, time.Minute).WithMaxCooldown(time.Hour)

	_, _ = r.DescribeResume(context.Background(), "resume")
	r.cool.mu.Lock()
	left := time.Until(r.cool.until["groq"])
	r.cool.mu.Unlock()
	if left > time.Hour {
		t.Errorf("cooldown %s should be capped at 1h", left)
	}
}

// timeoutErr is what an http.Client gives when the provider doesn't answer within its Timeout.
type timeoutErr struct{}

func (timeoutErr) Error() string   { return "Client.Timeout exceeded while awaiting headers" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func TestProviderThatTimesOutIsSkipped(t *testing.T) {
	gemini := &countingLLM{name: "gemini", err: fmt.Errorf("gemini: Post: %w", timeoutErr{})}
	groq := &countingLLM{name: "groq"}
	r := NewRouter([]LLM{gemini, groq}, nil, nil, 25, time.Minute).WithTimeoutCooldown(10 * time.Minute)

	for range 3 {
		_, _ = r.DescribeResume(context.Background(), "resume")
	}
	if gemini.calls != 1 || groq.calls != 3 {
		t.Errorf("gemini asked %d times (want 1, then skipped), groq %d", gemini.calls, groq.calls)
	}

	r.cool.mu.Lock()
	left := time.Until(r.cool.until["gemini"])
	r.cool.mu.Unlock()
	if left < 9*time.Minute || left > 10*time.Minute {
		t.Errorf("gemini skipped for %s, want about 10m", left)
	}
}

func TestCallerTimeoutDoesNotBlameTheProvider(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	r := NewRouter(nil, nil, nil, 25, time.Minute).WithTimeoutCooldown(10 * time.Minute)
	gemini := &countingLLM{name: "gemini"}
	if r.coolDown(ctx, gemini, fmt.Errorf("gemini: %w", context.DeadlineExceeded)) || r.cooling(gemini) {
		t.Error("a request cut short by the caller's own deadline should not skip the provider")
	}
	if r.coolDown(context.Background(), gemini, errors.New("gemini: status 400")) {
		t.Error("an ordinary error should not skip the provider")
	}
}

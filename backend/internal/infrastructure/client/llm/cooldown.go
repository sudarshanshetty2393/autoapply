package llm

import (
	"context"
	"errors"
	"net"
	"regexp"
	"sync"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// retryHint finds a provider's own wait in its error text, e.g. Groq's "Please try again in 4m47.28s" or
// Gemini's "Please retry in 23.5s".
var retryHint = regexp.MustCompile(`(?i)(?:try again|retry) in ((?:\d+h)?(?:\d+m)?(?:\d+(?:\.\d+)?s)?)`)

// cooldowns remembers until when each rate-limited provider is skipped, so a provider that said "try again in
// five minutes" isn't asked again every few seconds.
type cooldowns struct {
	mu    sync.Mutex
	until map[string]time.Time
}

// WithMaxCooldown caps how long a rate-limited provider is skipped (LLM_MAXCOOLDOWNMINUTES).
func (r *Router) WithMaxCooldown(d time.Duration) *Router {
	r.maxCooldown = d
	return r
}

// WithTimeoutCooldown sets how long a provider that didn't answer in time is skipped (LLM_TIMEOUTCOOLDOWNMINUTES).
func (r *Router) WithTimeoutCooldown(d time.Duration) *Router {
	r.timeoutCooldown = d
	return r
}

// cooling reports whether the provider is still being skipped after a rate limit.
func (r *Router) cooling(p LLM) bool {
	r.cool.mu.Lock()
	defer r.cool.mu.Unlock()

	return time.Now().Before(r.cool.until[p.Name()])
}

// coolDown skips a provider that answered with a rate limit: for its Retry-After, or the wait its message names,
// or LLM_RATELIMITSNOOZESEC; never longer than the max cooldown. A provider that didn't answer in time is skipped
// for LLM_TIMEOUTCOOLDOWNMINUTES, so the next calls don't each wait out the timeout too (a timeout of ctx itself is
// the caller's, not the provider's). It reports whether the provider is now cooling down.
func (r *Router) coolDown(ctx context.Context, p LLM, err error) bool {
	if timedOut(ctx, err) {
		if r.timeoutCooldown <= 0 {
			return false
		}
		r.skip(p, r.timeoutCooldown)
		logger.GetLogger().WarnCtx(ctx, "%s didn't answer in time; skipping it for %s", p.Name(), r.timeoutCooldown)
		return true
	}

	var se *statusError
	if !errors.As(err, &se) || !se.rateLimited() {
		return false
	}

	wait := se.retryAfter
	if wait <= 0 {
		if m := retryHint.FindStringSubmatch(se.body); m != nil && m[1] != "" {
			if d, perr := time.ParseDuration(m[1]); perr == nil {
				wait = d
			}
		}
	}
	if wait <= 0 {
		wait = r.snoozeAfter
	}
	if r.maxCooldown > 0 && wait > r.maxCooldown {
		wait = r.maxCooldown
	}

	r.skip(p, wait)
	logger.GetLogger().WarnCtx(ctx, "%s is rate limited; skipping it for %s", p.Name(), wait.Round(time.Second))

	return true
}

func (r *Router) skip(p LLM, wait time.Duration) {
	r.cool.mu.Lock()
	defer r.cool.mu.Unlock()

	if r.cool.until == nil {
		r.cool.until = map[string]time.Time{}
	}
	r.cool.until[p.Name()] = time.Now().Add(wait)
}

// timedOut reports whether err is the provider's request timing out while ctx itself still had time.
func timedOut(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}

	var ne net.Error

	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// soonestFree is how long until the first cooling provider is free again (snoozeAfter when none is cooling
// down). Providers failing for other reasons don't count: waiting won't fix them.
func (r *Router) soonestFree(providers []LLM) time.Duration {
	r.cool.mu.Lock()
	defer r.cool.mu.Unlock()

	now := time.Now()
	soonest := time.Duration(0)
	for _, p := range providers {
		left := r.cool.until[p.Name()].Sub(now)
		if !p.Configured() || left <= 0 {
			continue
		}
		if soonest == 0 || left < soonest {
			soonest = left
		}
	}

	if soonest == 0 {
		return r.snoozeAfter
	}

	return soonest
}

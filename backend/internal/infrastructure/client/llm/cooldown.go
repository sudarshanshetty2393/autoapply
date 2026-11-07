package llm

import (
	"errors"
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

// cooling reports whether the provider is still being skipped after a rate limit.
func (r *Router) cooling(p LLM) bool {
	r.cool.mu.Lock()
	defer r.cool.mu.Unlock()

	return time.Now().Before(r.cool.until[p.Name()])
}

// coolDown skips a provider that answered with a rate limit: for its Retry-After, or the wait its message names,
// or LLM_RATELIMITSNOOZESEC; never longer than the max cooldown. It reports whether err was a rate limit.
func (r *Router) coolDown(p LLM, err error) bool {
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

	r.cool.mu.Lock()
	if r.cool.until == nil {
		r.cool.until = map[string]time.Time{}
	}
	r.cool.until[p.Name()] = time.Now().Add(wait)
	r.cool.mu.Unlock()

	logger.GetLogger().Warnf("%s is rate limited; skipping it for %s", p.Name(), wait.Round(time.Second))

	return true
}

// soonestFree is how long until the first rate-limited provider is free again (snoozeAfter when none is cooling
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

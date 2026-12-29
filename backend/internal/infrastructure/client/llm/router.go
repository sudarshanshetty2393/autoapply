package llm

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const defaultSnooze = time.Minute

// Router tries providers in the configured order and validates every answer.
// With no provider configured it falls back to KeywordAnalyze.
type Router struct {
	analyzers   []LLM
	mappers     []LLM
	embedder    Embedder
	people      PeopleFinder
	maxSkills   int
	snoozeAfter time.Duration

	maxResumeChars  int
	maxResumeSkills int
	maxCooldown     time.Duration
	timeoutCooldown time.Duration
	cool            cooldowns
}

func NewRouter(analyzers []LLM, mappers []LLM, embedder Embedder, maxSkills int, snoozeAfter time.Duration) *Router {
	return &Router{analyzers: analyzers, mappers: mappers, embedder: embedder, maxSkills: maxSkills, snoozeAfter: snoozeAfter}
}

// AnalyzerNames lists the analysis providers that have a key, in the order they are tried.
func (r *Router) AnalyzerNames() []string {
	names := []string{}
	for _, p := range r.analyzers {
		if p.Configured() {
			names = append(names, p.Name())
		}
	}

	return names
}

// HasLLM reports whether any analysis provider has a key.
func (r *Router) HasLLM() bool {
	return slices.ContainsFunc(r.analyzers, func(p LLM) bool { return p.Configured() })
}

func (r *Router) CanEmbed() bool {
	return r.embedder != nil && r.embedder.Configured()
}

func (r *Router) CanMapFields() bool {
	return slices.ContainsFunc(r.mappers, func(p LLM) bool { return p.Configured() })
}

// AnalyzeJD returns a validated analysis. Rate limits on every provider give a
// *RateLimitedError so the caller can wait and retry.
func (r *Router) AnalyzeJD(ctx context.Context, title string, jd string) (JDAnalysis, error) {
	if !r.HasLLM() {
		return KeywordAnalyze(title, jd, r.maxSkills), nil
	}

	input := "Job title: " + title + "\n\n" + jd
	var lastErr error
	limited := false

	for _, p := range r.analyzers {
		if !p.Configured() {
			continue
		}
		if r.cooling(p) {
			limited = true
			continue
		}

		analysis, err := p.AnalyzeJD(ctx, input)
		if err == nil {
			if verr := r.Normalize(&analysis); verr == nil {
				return analysis, nil
			} else {
				err = verr
			}
		}

		logger.GetLogger().WarnCtx(ctx, "jd analysis with %s failed: %v", p.Name(), err)
		lastErr = err

		if r.coolDown(ctx, p, err) {
			limited = true
		}
	}

	if limited {
		return JDAnalysis{}, &RateLimitedError{RetryAfter: r.soonestFree(r.analyzers), Provider: "all providers"}
	}

	return JDAnalysis{}, lastErr
}

// MapField returns the matching key, or "" when no provider is configured or none matches.
func (r *Router) MapField(ctx context.Context, label string, keys []string) (string, error) {
	var lastErr error

	for _, p := range r.mappers {
		if !p.Configured() || r.cooling(p) {
			continue
		}

		key, err := p.MapField(ctx, label, keys)
		if err != nil {
			r.coolDown(ctx, p, err)
			lastErr = err
			continue
		}

		if key == NoMatchKey || !slices.Contains(keys, key) {
			return "", nil
		}

		return key, nil
	}

	return "", lastErr
}

func (r *Router) Embed(ctx context.Context, text string) ([]float32, error) {
	if !r.CanEmbed() {
		return nil, ErrNotConfigured
	}

	return r.embedder.Embed(ctx, text)
}

// Normalize checks and cleans an analysis: known categories, dictionary skill
// names, no duplicates, skills not in both lists, sane experience numbers.
func (r *Router) Normalize(a *JDAnalysis) error {
	a.RoleCategory = strings.ToUpper(strings.TrimSpace(a.RoleCategory))
	if !slices.Contains(RoleCategories, a.RoleCategory) {
		return fmt.Errorf("%w: unknown role category %q", ErrInvalidOutput, a.RoleCategory)
	}

	a.Seniority = strings.ToUpper(strings.TrimSpace(a.Seniority))
	if !slices.Contains(Seniorities, a.Seniority) {
		a.Seniority = SeniorityUnknown
	}

	a.MustHaveSkills = cleanSkills(a.MustHaveSkills, nil, r.maxSkills)
	a.NiceToHaveSkills = cleanSkills(a.NiceToHaveSkills, a.MustHaveSkills, r.maxSkills)
	a.Domain = strings.TrimSpace(a.Domain)

	if a.ExperienceMinYears != nil && (*a.ExperienceMinYears < 0 || *a.ExperienceMinYears > maxYears) {
		a.ExperienceMinYears = nil
	}
	if a.ExperienceMaxYears != nil && (*a.ExperienceMaxYears < 0 || *a.ExperienceMaxYears > maxYears) {
		a.ExperienceMaxYears = nil
	}
	if a.ExperienceMinYears != nil && a.ExperienceMaxYears != nil && *a.ExperienceMinYears > *a.ExperienceMaxYears {
		a.ExperienceMinYears, a.ExperienceMaxYears = a.ExperienceMaxYears, a.ExperienceMinYears
	}

	return nil
}

func cleanSkills(values []string, exclude []string, limit int) []string {
	dict := skills.Default()
	seen := map[string]bool{}
	for _, e := range exclude {
		seen[strings.ToLower(e)] = true
	}

	result := []string{}
	for _, v := range values {
		name := dict.Normalize(v)
		if name == "" || len(name) > 40 || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		result = append(result, name)
		if limit > 0 && len(result) == limit {
			break
		}
	}

	return result
}

// IsRateLimited reports whether err asks the caller to wait before retrying.
func IsRateLimited(err error) (time.Duration, bool) {
	var rl *RateLimitedError
	if errors.As(err, &rl) {
		if rl.RetryAfter <= 0 {
			return defaultSnooze, true
		}
		return rl.RetryAfter, true
	}

	return 0, false
}

package llm

import (
	"context"
	"fmt"
	"strings"
)

const (
	maxFitPoints   = 3
	maxFitPoint    = 160
	fitJobChars    = 8000
	fitResumeChars = 10000
	maxFitScore    = 100
)

// Fit verdicts, strongest first.
const (
	FitStrong  = "STRONG"
	FitGood    = "GOOD"
	FitStretch = "STRETCH"
	FitWeak    = "WEAK"
)

// FitReview is the AI's reading of one resume against one job, both read in full: how well the person fits, why,
// and what the job asks for that the resume doesn't show.
type FitReview struct {
	Score    int      `json:"score"`
	Verdict  string   `json:"verdict"`
	Reasons  []string `json:"reasons"`
	Gaps     []string `json:"gaps"`
	Provider string   `json:"-"`
}

const fitReviewSystemPrompt = `You are an experienced technical recruiter in India. You read one job description and
one candidate's resume (contact details removed) and judge how well the candidate fits THIS job, the way a hiring
manager would shortlist. Judge by the job's actual duties and requirements, not by keyword overlap.
score: 0-100, calibrated:
  85-100 strong: meets nearly every must-have requirement and the experience asked for; a clear shortlist.
  70-84 good: meets the core requirements; a few gaps that are easy to learn on the job.
  50-69 stretch: has the basics, but misses important requirements or is short on experience.
  0-49 weak: a different kind of work, or misses several must-haves.
verdict: STRONG, GOOD, STRETCH or WEAK, matching the score bands above.
Experience: compare the job's required years with the candidate's full-time work (internships count for little).
A fresher fits jobs for freshers or 0-2 years; do not mark a fresher down for entry-level jobs.
reasons: up to 3 short, specific points on why the candidate fits, each naming evidence from the resume, e.g.
  "Built Spring Boot REST services at ABC for 2 years; the job's main stack". No generic praise.
gaps: up to 3 requirements of the job the resume doesn't show, most important first, e.g. "Asks for Kubernetes;
  the resume doesn't show it". Leave out nice-to-haves unless the job stresses them. Empty when there are none.
Write reasons and gaps in plain English, each under 25 words, addressed to the candidate ("you", "your").`

func fitReviewSchema() map[string]any {
	list := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"score":   map[string]any{"type": "integer"},
			"verdict": map[string]any{"type": "string", "enum": []string{FitStrong, FitGood, FitStretch, FitWeak}},
			"reasons": list,
			"gaps":    list,
		},
		"required":             []string{"score", "verdict", "reasons", "gaps"},
		"additionalProperties": false,
	}
}

// ReviewFit reads a resume (already redacted) against a job description and returns the fit.
func (r *Router) ReviewFit(ctx context.Context, jobTitle string, company string, jd string, resume string) (FitReview, error) {
	if !r.HasLLM() {
		return FitReview{}, ErrNotConfigured
	}

	user := fmt.Sprintf("JOB\nTitle: %s\nCompany: %s\n\n%s\n\nRESUME\n%s",
		jobTitle, company, truncate(jd, fitJobChars), truncate(resume, fitResumeChars))

	var out FitReview
	provider, err := r.structured(ctx, "fit review", fitReviewSystemPrompt, user, fitReviewSchema(), &out)
	if err != nil {
		return FitReview{}, err
	}

	return cleanFit(out, provider)
}

// cleanFit keeps the score in range, makes the verdict agree with it, and trims the points.
func cleanFit(f FitReview, provider string) (FitReview, error) {
	if f.Score < 0 || f.Score > maxFitScore {
		return FitReview{}, fmt.Errorf("%w: fit score %d", ErrInvalidOutput, f.Score)
	}

	f.Provider = provider
	f.Verdict = VerdictFor(f.Score)
	f.Reasons = cleanPoints(f.Reasons)
	f.Gaps = cleanPoints(f.Gaps)

	return f, nil
}

// VerdictFor is the verdict for a fit score, so the label never disagrees with the number.
func VerdictFor(score int) string {
	switch {
	case score >= 85: //nolint:mnd // the bands of the prompt
		return FitStrong
	case score >= 70: //nolint:mnd // the bands of the prompt
		return FitGood
	case score >= 50: //nolint:mnd // the bands of the prompt
		return FitStretch
	default:
		return FitWeak
	}
}

func cleanPoints(points []string) []string {
	out := []string{}
	for _, p := range points {
		if p = clip(strings.TrimSpace(p), maxFitPoint); p != "" && len(out) < maxFitPoints {
			out = append(out, p)
		}
	}

	return out
}

package llm

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const (
	maxFocusRole        = 80
	maxFocusStack       = 10
	maxFocusDomains     = 5
	maxFocusDomain      = 40
	maxFocusSummary     = 300
	maxPickReason       = 200
	defaultResumeChar   = 12000
	defaultResumeSkills = 50
	minNameWord         = 3
	redacted            = "[removed]"
)

// ResumeFocus is the AI's reading of a whole resume: what work it is aimed at and its main tools, most
// important first. Matching uses it to pick the right resume for each job.
type ResumeFocus struct {
	Role      string   `json:"role"`
	MainStack []string `json:"mainStack"`
	// Skills are every skill the resume shows, most important first, named like the job reader names them
	Skills  []string `json:"skills"`
	Domains []string `json:"domains"`
	Summary string   `json:"summary"`
	// ExperienceYears is full-time work experience in years (internships and projects don't count); 0 for a student
	// or fresher. GraduationYear is the year the latest degree ends (or ended), 0 if the resume doesn't say.
	ExperienceYears float64 `json:"experienceYears"`
	GraduationYear  int     `json:"graduationYear"`
	Provider        string  `json:"-"`
}

// ResumeOption is one resume offered to PickResume, described by its focus (never the resume itself).
type ResumeOption struct {
	Name      string
	Role      string
	MainStack []string
	Summary   string
}

const describeResumeSystemPrompt = `You read a candidate's resume for a job-matching tool: it matches the resume's
skills against job requirements and picks the best of several resumes for each job. Contact details have been
removed. Return only what the resume states or clearly shows. Do not invent skills.
role: the job the resume targets, in a few words, e.g. "Java backend developer", "Full stack developer (React, Node)",
  "Data analyst". Judge by the experience and projects, not only the headline.
mainStack: the skills the resume is strongest in, most important first (what the experience and projects lean on
  most), at most 10.
skills: every skill the resume shows anywhere: skills sections, experience bullets, projects, certifications and
  education. Most important first. Include a skill used in a project even if it isn't in the skills section.
domains: business domains the experience is in, e.g. "fintech", "e-commerce"; empty if unclear.
summary: two short sentences on what makes this resume different, e.g. its strongest experience.
experienceYears: total full-time work experience in years, from the dates of the jobs listed (e.g. "Jun 2023 -
  Present" in 2026 is 3). Count overlapping jobs once. Internships, training, freelance projects and college projects
  don't count. 0 for a student or a fresher with no full-time job. One decimal at most.
graduationYear: the year the most recent degree ends or ended (expected year for a student), 0 if not stated.
` + skillNamingRules

const pickResumeSystemPrompt = `You choose which of a candidate's resumes fits a job best. Each resume is described by
the role it targets, its main stack (most important first) and a summary. Prefer the resume whose role and main
stack match the job's title and its main requirements. Answer with the resume's number and one short reason that
names what fits, e.g. "Java and Spring Boot backend, the job's main stack".`

func describeResumeSchema() map[string]any {
	list := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"role": map[string]any{"type": "string"}, "mainStack": list, "skills": list, "domains": list,
			"summary":         map[string]any{"type": "string"},
			"experienceYears": map[string]any{"type": "number"},
			"graduationYear":  map[string]any{"type": "integer"},
		},
		"required":             []string{"role", "mainStack", "skills", "domains", "summary", "experienceYears", "graduationYear"},
		"additionalProperties": false,
	}
}

func pickResumeSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"resume": map[string]any{"type": "integer"},
			"reason": map[string]any{"type": "string"},
		},
		"required":             []string{"resume", "reason"},
		"additionalProperties": false,
	}
}

var (
	emailPattern = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
	urlPattern   = regexp.MustCompile(`(?i)\b(https?://\S+|www\.\S+|(linkedin|github|gitlab|leetcode)\.com/\S*)`)
	phonePattern = regexp.MustCompile(`(\+?\d[\d\s().-]{7,}\d)`)
)

// RedactContacts removes email addresses, links, phone numbers and the given names from resume text before it
// is sent to an AI provider.
func RedactContacts(text string, names ...string) string {
	text = emailPattern.ReplaceAllString(text, redacted)
	text = urlPattern.ReplaceAllString(text, redacted)
	text = phonePattern.ReplaceAllStringFunc(text, func(m string) string {
		digits := 0
		for _, r := range m {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits >= 10 { //nolint:mnd // a phone number has at least 10 digits; years and scores have fewer
			return redacted
		}
		return m
	})

	for _, name := range names {
		for _, word := range strings.Fields(name) {
			if len([]rune(word)) < minNameWord {
				continue
			}
			text = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(word)+`\b`).ReplaceAllString(text, redacted)
		}
	}

	return text
}

// WithResumeSkills caps how many skills are kept from a resume (RESUME_MAXSKILLS).
func (r *Router) WithResumeSkills(n int) *Router {
	r.maxResumeSkills = n
	return r
}

func (r *Router) resumeSkillLimit() int {
	if r.maxResumeSkills > 0 {
		return r.maxResumeSkills
	}

	return defaultResumeSkills
}

// WithResumeChars caps how much resume text is sent when describing a resume (LLM_MAXRESUMECHARS).
func (r *Router) WithResumeChars(n int) *Router {
	r.maxResumeChars = n
	return r
}

// DescribeResume reads a resume (contact details already removed) and returns its focus. Rate limits on every
// provider give a *RateLimitedError.
func (r *Router) DescribeResume(ctx context.Context, text string) (ResumeFocus, error) {
	if !r.HasLLM() {
		return ResumeFocus{}, ErrNotConfigured
	}

	limit := r.maxResumeChars
	if limit <= 0 {
		limit = defaultResumeChar
	}

	var focus ResumeFocus

	provider, err := r.structured(ctx, "resume description", describeResumeSystemPrompt, truncate(text, limit), describeResumeSchema(), &focus)
	if err != nil {
		return ResumeFocus{}, err
	}

	focus.Provider = provider
	focus.Role = clip(strings.TrimSpace(focus.Role), maxFocusRole)
	focus.MainStack = cleanSkills(focus.MainStack, nil, maxFocusStack)
	focus.Skills = cleanSkills(append(append([]string{}, focus.MainStack...), focus.Skills...), nil, r.resumeSkillLimit())
	focus.Summary = clip(strings.TrimSpace(focus.Summary), maxFocusSummary)

	domains := []string{}
	for _, d := range focus.Domains {
		if d = clip(strings.TrimSpace(d), maxFocusDomain); d != "" && len(domains) < maxFocusDomains {
			domains = append(domains, d)
		}
	}
	focus.Domains = domains

	if focus.Role == "" && len(focus.MainStack) == 0 {
		return ResumeFocus{}, fmt.Errorf("%w: empty resume description", ErrInvalidOutput)
	}

	return focus, nil
}

// PickResume chooses one of options for the job and says why. It returns the option's index.
func (r *Router) PickResume(ctx context.Context, job string, options []ResumeOption) (int, string, error) {
	if !r.HasLLM() {
		return 0, "", ErrNotConfigured
	}

	var b strings.Builder
	b.WriteString(job)
	b.WriteString("\n\nResumes:\n")
	for i, o := range options {
		fmt.Fprintf(&b, "%d. %s\n   Role: %s\n   Main stack: %s\n   Summary: %s\n",
			i+1, o.Name, o.Role, strings.Join(o.MainStack, ", "), o.Summary)
	}

	var out struct {
		Resume int    `json:"resume"`
		Reason string `json:"reason"`
	}

	if _, err := r.structured(ctx, "resume pick", pickResumeSystemPrompt, b.String(), pickResumeSchema(), &out); err != nil {
		return 0, "", err
	}

	if out.Resume < 1 || out.Resume > len(options) {
		return 0, "", fmt.Errorf("%w: resume %d of %d", ErrInvalidOutput, out.Resume, len(options))
	}

	return out.Resume - 1, clip(strings.TrimSpace(out.Reason), maxPickReason), nil
}

// structured asks each configured analysis provider in turn and returns the name of the one that answered.
func (r *Router) structured(ctx context.Context, what string, system string, user string, schema map[string]any, out any) (string, error) {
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

		err := p.Structured(ctx, system, user, schema, out)
		if err == nil {
			return p.Name(), nil
		}

		logger.GetLogger().WarnCtx(ctx, "%s with %s failed: %v", what, p.Name(), err)
		lastErr = err

		if r.coolDown(ctx, p, err) {
			limited = true
		}
	}

	if limited {
		return "", &RateLimitedError{RetryAfter: r.soonestFree(r.analyzers), Provider: "all providers"}
	}

	return "", lastErr
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n]))
	}

	return s
}

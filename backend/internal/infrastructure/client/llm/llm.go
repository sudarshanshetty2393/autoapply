// Package llm analyses job descriptions and maps form labels with an LLM. Only the
// job description text or a form label is ever sent, never personal data.
package llm

import (
	"context"
	"errors"
	"time"
)

// Role categories (requirements §5).
const (
	RoleBackend   = "BACKEND"
	RoleFrontend  = "FRONTEND"
	RoleFullStack = "FULL_STACK"
	RoleMobile    = "MOBILE"
	RoleData      = "DATA"
	RoleDevOps    = "DEVOPS"
	RoleML        = "ML"
	RoleQA        = "QA"
	RoleOther     = "OTHER"

	SeniorityIntern  = "INTERN"
	SeniorityJunior  = "JUNIOR"
	SeniorityMid     = "MID"
	SenioritySenior  = "SENIOR"
	SeniorityStaff   = "STAFF"
	SeniorityManager = "MANAGER"
	SeniorityUnknown = "UNKNOWN"

	NoMatchKey      = "NONE"
	ProviderKeyword = "keyword"
)

var (
	RoleCategories = []string{RoleBackend, RoleFrontend, RoleFullStack, RoleMobile, RoleData, RoleDevOps, RoleML, RoleQA, RoleOther}
	Seniorities    = []string{
		SeniorityIntern, SeniorityJunior, SeniorityMid, SenioritySenior, SeniorityStaff, SeniorityManager, SeniorityUnknown,
	}

	ErrNotConfigured = errors.New("llm: provider not configured")
	ErrInvalidOutput = errors.New("llm: invalid output")
)

// RateLimitedError means every provider was busy; retry after the given time.
type RateLimitedError struct {
	RetryAfter time.Duration
	Provider   string
}

func (e *RateLimitedError) Error() string {
	return "llm: rate limited by " + e.Provider
}

// JDAnalysis is the structured reading of one job description.
type JDAnalysis struct {
	RoleCategory       string   `json:"roleCategory"`
	MustHaveSkills     []string `json:"mustHaveSkills"`
	NiceToHaveSkills   []string `json:"niceToHaveSkills"`
	Seniority          string   `json:"seniority"`
	Domain             string   `json:"domain"`
	ExperienceMinYears *int     `json:"experienceMinYears"`
	ExperienceMaxYears *int     `json:"experienceMaxYears"`
	Provider           string   `json:"-"`
	Model              string   `json:"-"`
}

// LLM is one provider (requirements "Core Go interfaces").
type LLM interface {
	Name() string
	Configured() bool
	AnalyzeJD(ctx context.Context, jd string) (JDAnalysis, error)
	MapField(ctx context.Context, label string, keys []string) (string, error)
}

// Embedder turns text into a vector for similarity scoring.
type Embedder interface {
	Configured() bool
	Embed(ctx context.Context, text string) ([]float32, error)
}

// Package source fetches job postings from ATS job boards and normalizes them.
package source

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/workmodeenum"
)

// JobRecord is one posting in the common shape used for every ATS (requirements §4.2).
type JobRecord struct {
	ExternalId     string
	Title          string
	Department     string
	Locations      []string
	WorkMode       string
	ExperienceText string
	SalaryMin      *float64
	SalaryMax      *float64
	SalaryCurrency string
	SalaryPeriod   string
	PostedAt       *time.Time
	JdText         string
	ApplyURL       string
	// KeepStoredDetails: the adapter didn't fetch this job's page again (one request per job is expensive),
	// so the crawl keeps the description, locations, work mode, experience and salary it already has.
	KeepStoredDetails bool
}

// Source is one ATS adapter (requirements "Core Go interfaces").
type Source interface {
	ATS() atsenum.ATS
	// Detect reports whether careersURL belongs to this ATS and returns the board token.
	Detect(careersURL string) (string, bool)
	FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error)
}

// IncrementalSource is a board whose list has no descriptions, so each one costs a request. It reads full
// details only for jobs not in known (by external id), a bounded number per crawl, newest first; the rest
// come in on later crawls. Known jobs come back with KeepStoredDetails.
type IncrementalSource interface {
	Source
	FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error)
}

var (
	remotePattern     = regexp.MustCompile(`(?i)\bremote\b|work from home|\bwfh\b`)
	hybridPattern     = regexp.MustCompile(`(?i)\bhybrid\b`)
	experiencePattern = regexp.MustCompile(
		`(?i)(\d{1,2}\s*(?:\+|plus)?\s*(?:-|–|to)?\s*\d{0,2}\s*\+?\s*(?:years?|yrs?))(?:\s+of)?(?:\s+\w+){0,3}\s+experience|` +
			`(?i)experience\s*(?:of|:)?\s*(\d{1,2}\s*(?:\+|plus)?\s*(?:-|–|to)?\s*\d{0,2}\s*\+?\s*(?:years?|yrs?))`)
)

// guessWorkMode reads remote/hybrid hints from the ATS value, locations and title.
func guessWorkMode(atsValue string, texts ...string) string {
	switch strings.ToLower(strings.ReplaceAll(atsValue, "-", "")) {
	case "remote":
		return string(workmodeenum.REMOTE)
	case "hybrid":
		return string(workmodeenum.HYBRID)
	case "onsite", "inoffice", "office":
		return string(workmodeenum.ONSITE)
	}

	joined := strings.Join(texts, " ")

	switch {
	case hybridPattern.MatchString(joined):
		return string(workmodeenum.HYBRID)
	case remotePattern.MatchString(joined):
		return string(workmodeenum.REMOTE)
	default:
		return ""
	}
}

// findExperience returns the first "N-M years experience" phrase in the JD, if any.
func findExperience(jd string) string {
	m := experiencePattern.FindStringSubmatch(jd)
	if m == nil {
		return ""
	}

	for _, g := range m[1:] {
		if strings.TrimSpace(g) != "" {
			return strings.Join(strings.Fields(g), " ")
		}
	}

	return ""
}

func parseTime(layouts []string, value string) *time.Time {
	if value == "" {
		return nil
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			utc := t.UTC()
			return &utc
		}
	}

	return nil
}

func uniqueNonEmpty(values ...string) []string {
	seen := map[string]bool{}
	result := []string{}

	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		seen[strings.ToLower(v)] = true
		result = append(result, v)
	}

	return result
}

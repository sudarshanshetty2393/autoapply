package source

import (
	"bytes"
	"context"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// otherATS are recognised (stored on the company) but have no Phase 1 adapter.
var otherATS = []struct {
	ats     atsenum.ATS
	pattern *regexp.Regexp
}{
	{atsenum.WORKDAY, regexp.MustCompile(`(?i)myworkdayjobs\.com|\.workday\.com`)},
	{atsenum.SMARTRECRUITERS, regexp.MustCompile(`(?i)smartrecruiters\.com`)},
	{atsenum.WORKABLE, regexp.MustCompile(`(?i)apply\.workable\.com|\.workable\.com`)},
	{atsenum.RECRUITEE, regexp.MustCompile(`(?i)\.recruitee\.com`)},
	{atsenum.DARWINBOX, regexp.MustCompile(`(?i)darwinbox\.(?:in|com)`)},
	{atsenum.KEKA, regexp.MustCompile(`(?i)\.keka\.com`)},
	{atsenum.ZOHO_RECRUIT, regexp.MustCompile(`(?i)zohorecruit\.|recruit\.zoho\.`)},
	{atsenum.FRESHTEAM, regexp.MustCompile(`(?i)freshteam\.com`)},
}

// Detection is what the detector found for a careers URL.
type Detection struct {
	ATS        atsenum.ATS
	BoardToken string
	FinalURL   string
}

type Registry struct {
	fetcher *Fetcher
	sources []Source
}

func NewRegistry(fetcher *Fetcher) *Registry {
	return &Registry{
		fetcher: fetcher,
		sources: []Source{NewGreenhouse(fetcher), NewLever(fetcher), NewAshby(fetcher)},
	}
}

// NewRegistryWith builds a registry from given sources (tests).
func NewRegistryWith(fetcher *Fetcher, sources ...Source) *Registry {
	return &Registry{fetcher: fetcher, sources: sources}
}

func (r *Registry) Get(ats atsenum.ATS) (Source, bool) {
	for _, s := range r.sources {
		if s.ATS() == ats {
			return s, true
		}
	}

	return nil, false
}

// DetectURL recognises the ATS from the URL alone (no network).
func (r *Registry) DetectURL(careersURL string) (Detection, bool) {
	for _, s := range r.sources {
		if token, ok := s.Detect(careersURL); ok {
			return Detection{ATS: s.ATS(), BoardToken: token, FinalURL: careersURL}, true
		}
	}

	for _, o := range otherATS {
		if o.pattern.MatchString(careersURL) {
			return Detection{ATS: o.ats, FinalURL: careersURL}, true
		}
	}

	return Detection{}, false
}

// Detect tries the URL first, then fetches the page and looks at the final URL
// after redirects and at links, scripts and iframes that point to an ATS.
func (r *Registry) Detect(ctx context.Context, careersURL string) (Detection, error) {
	if d, ok := r.DetectURL(careersURL); ok {
		return d, nil
	}

	body, finalURL, err := r.fetcher.GetPage(ctx, careersURL)
	if err != nil {
		return Detection{}, err
	}

	if d, ok := r.DetectURL(finalURL); ok {
		d.FinalURL = finalURL
		return d, nil
	}

	if d, ok := r.detectInPage(body); ok {
		d.FinalURL = finalURL
		return d, nil
	}

	return Detection{ATS: atsenum.UNKNOWN, FinalURL: finalURL}, nil
}

func (r *Registry) detectInPage(body []byte) (Detection, bool) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return Detection{}, false
	}

	var found Detection
	var ok bool

	doc.Find("a[href], script[src], iframe[src], link[href], form[action]").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		for _, attr := range []string{"href", "src", "action"} {
			if value, exists := s.Attr(attr); exists && strings.Contains(value, ".") {
				if d, hit := r.DetectURL(value); hit && d.ATS != atsenum.UNKNOWN {
					found, ok = d, true
					return d.BoardToken == "" // keep looking if we still lack a token
				}
			}
		}
		return true
	})

	return found, ok
}

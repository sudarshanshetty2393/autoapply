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
	{atsenum.ZOHO_RECRUIT, regexp.MustCompile(`(?i)zohorecruit\.|recruit\.zoho\.`)},
	{atsenum.FRESHTEAM, regexp.MustCompile(`(?i)freshteam\.com`)},
}

// Detection is what the detector found for a careers URL.
type Detection struct {
	ATS        atsenum.ATS
	BoardToken string
	FinalURL   string
	// SignIn: opening the careers page ended on a sign-in page (Google, Microsoft, Okta, a /login path…),
	// so applying there needs an account and can't be automated.
	SignIn bool
}

// signInPage matches where a careers page lands when it needs a login first.
var signInPage = regexp.MustCompile(`(?i)^https?://(?:accounts\.google\.com|login\.microsoftonline\.com|login\.live\.com|` +
	`[^/]*\.okta\.com|[^/]*\.auth0\.com|[^/]*\.onelogin\.com)|/(?:log-?in|sign-?in|sso|auth/(?:login|signin))(?:[/?#.]|$)`)

// LooksLikeSignIn reports whether a URL is a sign-in page.
func LooksLikeSignIn(u string) bool { return signInPage.MatchString(u) }

type Registry struct {
	fetcher *Fetcher
	sources []Source
}

// Settings tune the adapters whose boards are big or have no descriptions in their lists.
type Settings struct {
	// MaxDetailsPerCrawl bounds the one-request-per-job description reads (Eightfold, Oracle, Phenom, careers sites).
	MaxDetailsPerCrawl int
	// WorkdayMaxDetails is Workday's own bound: all its companies share one pace, so each crawl reads fewer.
	WorkdayMaxDetails int
	WorkdayMaxPages   int
	// Country: own-site boards (Amazon, Eightfold, Oracle, Phenom, careers sites, feeds) list jobs worldwide, so only this country's are read
	// ("" reads all).
	Country string
}

// NewRegistry has every job-board adapter.
func NewRegistry(fetcher *Fetcher, settings Settings) *Registry {
	return &Registry{
		fetcher: fetcher,
		sources: []Source{
			NewGreenhouse(fetcher), NewLever(fetcher), NewAshby(fetcher),
			NewWorkday(fetcher, settings.WorkdayMaxDetails, settings.WorkdayMaxPages, settings.Country),
			NewKeka(fetcher),
			NewAmazon(fetcher, settings.Country),
			NewEightfold(fetcher, settings.MaxDetailsPerCrawl, settings.Country),
			NewOracle(fetcher, settings.MaxDetailsPerCrawl, settings.Country),
			NewPhenom(fetcher, settings.MaxDetailsPerCrawl, settings.Country),
			NewCareersSite(fetcher, settings.MaxDetailsPerCrawl, settings.Country),
			NewJobFeed(fetcher, settings.Country),
		},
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

	signIn := LooksLikeSignIn(finalURL)

	if d, ok := r.DetectURL(finalURL); ok {
		d.FinalURL, d.SignIn = finalURL, signIn
		return d, nil
	}

	if d, ok := r.detectInPage(body); ok {
		d.FinalURL, d.SignIn = finalURL, signIn
		return d, nil
	}

	return Detection{ATS: atsenum.UNKNOWN, FinalURL: finalURL, SignIn: signIn}, nil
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

package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// jobPosting is the job data a careers page publishes for search engines (schema.org JobPosting in a JSON-LD script).
type jobPosting struct {
	Type            string          `json:"@type"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	DatePosted      string          `json:"datePosted"`
	Location        json.RawMessage `json:"jobLocation"`
	JobLocationType string          `json:"jobLocationType"`
	Graph           []jobPosting    `json:"@graph"`
}

type postingPlace struct {
	Address struct {
		Locality string          `json:"addressLocality"`
		Region   string          `json:"addressRegion"`
		Country  json.RawMessage `json:"addressCountry"`
	} `json:"address"`
}

// postingDates are the ways sites write datePosted.
var postingDates = []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04:05.000-0700", "2006-1-2"}

// readPosting finds the JobPosting in a job's page.
func readPosting(page []byte) (jobPosting, bool) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page))
	if err != nil {
		return jobPosting{}, false
	}

	var found jobPosting
	ok := false
	doc.Find(`script[type="application/ld+json"]`).EachWithBreak(func(_ int, s *goquery.Selection) bool {
		found, ok = decodePosting(s.Text())
		return !ok
	})

	return found, ok
}

func decodePosting(text string) (jobPosting, bool) {
	// some sites leave raw line breaks inside the texts, which JSON doesn't allow
	raw := []byte(strings.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, text))

	var many []jobPosting
	if json.Unmarshal(raw, &many) != nil {
		var one jobPosting
		if json.Unmarshal(raw, &one) != nil {
			return jobPosting{}, false
		}
		many = append([]jobPosting{one}, one.Graph...)
	}
	for _, p := range many {
		if p.Type == "JobPosting" && p.Title != "" {
			return p, true
		}
	}

	return jobPosting{}, false
}

// locations reads jobLocation: one place or a list of them, as "City, Region, Country".
func (p jobPosting) locations() []string {
	var places []postingPlace
	if json.Unmarshal(p.Location, &places) != nil {
		var one postingPlace
		if json.Unmarshal(p.Location, &one) != nil {
			return nil
		}
		places = []postingPlace{one}
	}

	result := make([]string, 0, len(places))
	for _, l := range places {
		result = append(result, joinPlace(l.Address.Locality, l.Address.Region, countryName(l.Address.Country)))
	}

	return uniqueNonEmpty(result...)
}

// countryName reads addressCountry: a name, a code, or a Country object.
func countryName(raw json.RawMessage) string {
	var name string
	if json.Unmarshal(raw, &name) != nil {
		var country struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(raw, &country) != nil {
			return ""
		}
		name = country.Name
	}
	if name == "IN" { // alone it is also Indiana
		return "India"
	}

	return name
}

func joinPlace(parts ...string) string {
	return strings.Join(uniqueNonEmpty(cleanAll(parts)...), ", ")
}

func cleanAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(html.UnescapeString(v)); !strings.EqualFold(v, "unavailable") {
			out = append(out, v)
		}
	}

	return out
}

// workMode reads remote or hybrid hints; the standard's only value for jobLocationType is TELECOMMUTE.
func (p jobPosting) workMode(texts ...string) string {
	kind := ""
	if strings.EqualFold(p.JobLocationType, "TELECOMMUTE") {
		kind = "remote"
	}

	return guessWorkMode(kind, texts...)
}

var errNoPosting = errors.New("the job's page has no job data")

// posting reads one job's page.
func (f *Fetcher) posting(ctx context.Context, pageURL string) (jobPosting, error) {
	page, _, err := f.GetPage(ctx, pageURL)
	if err != nil {
		return jobPosting{}, err
	}
	p, ok := readPosting(page)
	if !ok {
		return jobPosting{}, fmt.Errorf("%w: %s", errNoPosting, pageURL)
	}

	return p, nil
}

// pageBudget bounds the job pages one crawl reads. Once the site is busy or the time is up it reads no more.
type pageBudget struct {
	fetcher *Fetcher
	left    int
	paused  bool
}

// take reports whether one more page may be read, and counts it.
func (b *pageBudget) take(ctx context.Context) bool {
	if b.paused || b.left <= 0 || !b.fetcher.HasTimeForDetails(ctx) {
		return false
	}
	b.left--

	return true
}

// skips reports whether a page that failed only costs that job this crawl: it closed meanwhile, or the site wants a pause.
func (b *pageBudget) skips(ctx context.Context, err error) bool {
	if errors.Is(err, ErrNotFound) {
		return true
	}
	if b.fetcher.StopsCrawl(ctx, err) {
		b.paused = true
		return true
	}

	return false
}

package source

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// sitemapJob is a job's own page: /job/pune/data-engineer/287/1051 or /jobs/w38/47/principal-engineer-target-india.
var sitemapJob = regexp.MustCompile(`(?i)/jobs?/.+/.+`)

// CareersSite reads a company's own careers site from what it publishes for search engines: the sitemap lists the
// jobs, and each job's page carries its data (JobPosting). The board token is "{host}/{sitemap path}". A sitemap has no
// places, so only links that name the wanted country or a city in it are followed (IncrementalSource).
type CareersSite struct {
	fetcher   *Fetcher
	maxNew    int
	country   string
	baseURLFn func(host string) string // tests point this at a local server
}

func NewCareersSite(fetcher *Fetcher, maxNewPerCrawl int, country string) *CareersSite {
	return &CareersSite{
		fetcher: fetcher, maxNew: maxNewPerCrawl, country: country,
		baseURLFn: func(host string) string { return "https://" + host },
	}
}

func (c *CareersSite) ATS() atsenum.ATS { return atsenum.CAREERS_SITE }

// Detect: any address can have a sitemap; these sites come from the seed list.
func (c *CareersSite) Detect(string) (string, bool) { return "", false }

func (c *CareersSite) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	return c.FetchJobsKnowing(ctx, company, nil)
}

func (c *CareersSite) FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}
	host, path, ok := strings.Cut(token, "/")
	if !ok || host == "" || path == "" {
		return nil, fmt.Errorf("%w: careers site %q should look like jobs.acme.com/sitemap.xml", ErrNotFound, token)
	}

	base := c.baseURLFn(host)
	links, err := c.links(ctx, base+"/"+path)
	if err != nil {
		return nil, err
	}

	records, budget := []JobRecord{}, &pageBudget{fetcher: c.fetcher, left: c.maxNew}
	read, unreadable := 0, 0
	for _, link := range links {
		if !c.inCountry(link.Path) {
			continue
		}
		// the title of a known job is kept as stored too: the sitemap doesn't have it
		record := JobRecord{ExternalId: link.Path, ApplyURL: base + link.EscapedPath(), KeepStoredDetails: true}
		if !known[link.Path] {
			if !budget.take(ctx) {
				continue
			}
			posting, err := c.fetcher.posting(ctx, record.ApplyURL)
			if errors.Is(err, errNoPosting) {
				unreadable++
				continue
			}
			if err != nil {
				if budget.skips(ctx, err) {
					continue
				}
				return nil, err
			}
			read++
			if record, ok = c.record(record, posting); !ok {
				continue
			}
		}
		records = append(records, record)
	}
	if read == 0 && unreadable > 0 && len(records) == 0 {
		return nil, fmt.Errorf("%w: %s (%d pages)", errNoPosting, host, unreadable)
	}

	return records, nil
}

// links are the jobs in the sitemap. None at all means the site changed, not that every job closed.
func (c *CareersSite) links(ctx context.Context, sitemap string) ([]*url.URL, error) {
	body, _, err := c.fetcher.get(ctx, sitemap, "application/xml")
	if err != nil {
		return nil, err
	}

	var list struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("decoding %s: %w", sitemap, err)
	}

	links := []*url.URL{}
	for _, l := range list.URLs {
		u, err := url.Parse(strings.TrimSpace(l.Loc))
		if err == nil && sitemapJob.MatchString(u.Path) {
			links = append(links, u)
		}
	}
	if len(links) == 0 {
		return nil, fmt.Errorf("%w: %s lists no jobs", ErrNotFound, sitemap)
	}

	return links, nil
}

// inCountry reads a link's words ("/job/new-delhi/…", "/…-target-india"); the job's page has the last word.
func (c *CareersSite) inCountry(path string) bool {
	if c.country == "" {
		return true
	}
	for part := range strings.SplitSeq(path, "/") {
		if inCountry(strings.ReplaceAll(part, "-", " "), c.country) {
			return true
		}
	}

	return false
}

// record fills in a job from its page; false when it is in another country after all.
func (c *CareersSite) record(r JobRecord, p jobPosting) (JobRecord, bool) {
	r.KeepStoredDetails = false
	r.Title = strings.TrimSpace(HTMLToText(p.Title))
	r.Locations = p.locations()
	r.PostedAt = parseTime(postingDates, p.DatePosted)
	r.JdText = HTMLToText(p.Description)
	r.ExperienceText = findExperience(r.JdText)
	r.WorkMode = p.workMode(append(append([]string{}, r.Locations...), r.Title)...)

	return r, c.country == "" || len(r.Locations) == 0 || anyInCountry(r.Locations, c.country)
}

func anyInCountry(locations []string, country string) bool {
	for _, l := range locations {
		if inCountry(l, country) {
			return true
		}
	}

	return false
}

package source

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

const (
	phenomPageSize = 50
	phenomMaxPages = 40
)

// phenomDate is how the list writes postedDate: 2026-11-30T00:00:00.000+0000.
const phenomDate = "2006-01-02T15:04:05.000-0700"

// workdayApply is the end of a Workday link that opens the form at once; without it the link shows the job first.
var workdayApply = regexp.MustCompile(`(?i)^(https://[^/]+\.myworkdayjobs\.com/.+?)/apply(?:[/?].*)?$`)

// Phenom reads careers sites hosted on Phenom (Mastercard, Adobe, State Street…): companies whose forms are often on
// Workday but whose own site welcomes crawlers. The board token is "{host}/{country}/{language}" as in the site's
// address. The list has no descriptions, so each new job's page is one more request (IncrementalSource).
type Phenom struct {
	fetcher   *Fetcher
	maxNew    int
	country   string
	baseURLFn func(host string) string // tests point this at a local server
}

func NewPhenom(fetcher *Fetcher, maxNewPerCrawl int, country string) *Phenom {
	return &Phenom{
		fetcher: fetcher, maxNew: maxNewPerCrawl, country: country,
		baseURLFn: func(host string) string { return "https://" + host },
	}
}

func (p *Phenom) ATS() atsenum.ATS { return atsenum.PHENOM }

// Detect: these sites live on the companies' own addresses, so a link alone doesn't tell; they come from the seed list.
func (p *Phenom) Detect(string) (string, bool) { return "", false }

type phenomBoard struct{ host, country, language string }

func parsePhenomToken(token string) (phenomBoard, error) {
	parts := strings.Split(token, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return phenomBoard{}, fmt.Errorf("%w: phenom board %q should look like careers.acme.com/us/en", ErrNotFound, token)
	}

	return phenomBoard{host: parts[0], country: parts[1], language: parts[2]}, nil
}

type phenomJob struct {
	JobSeqNo         string   `json:"jobSeqNo"`
	Title            string   `json:"title"`
	Category         string   `json:"category"`
	CityStateCountry string   `json:"cityStateCountry"`
	Location         string   `json:"location"`
	MultiLocation    []string `json:"multi_location"`
	PostedDate       string   `json:"postedDate"`
	ApplyURL         string   `json:"applyUrl"`
}

type phenomList struct {
	RefineSearch struct {
		TotalHits *int `json:"totalHits"`
		Data      struct {
			Jobs []phenomJob `json:"jobs"`
		} `json:"data"`
	} `json:"refineSearch"`
}

func (p *Phenom) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	return p.FetchJobsKnowing(ctx, company, nil)
}

func (p *Phenom) FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}
	board, err := parsePhenomToken(token)
	if err != nil {
		return nil, err
	}

	base := p.baseURLFn(board.host)
	records, budget, listed := []JobRecord{}, &pageBudget{fetcher: p.fetcher, left: p.maxNew}, 0

	for range phenomMaxPages {
		list, err := p.page(ctx, base, board, listed)
		if err != nil {
			if listed > 0 && p.fetcher.StopsCrawl(ctx, err) {
				return records, fmt.Errorf("%w: %d jobs listed: %w", ErrPartialList, listed, err)
			}
			return nil, err
		}

		jobs := list.RefineSearch.Data.Jobs
		for _, j := range jobs {
			record, ok, err := p.record(ctx, base, board, j, known, budget)
			if err != nil {
				return nil, err
			}
			if ok {
				records = append(records, record)
			}
		}

		listed += len(jobs)
		if len(jobs) == 0 || listed >= *list.RefineSearch.TotalHits {
			return records, nil
		}
	}

	return records, fmt.Errorf("%w: %d jobs listed", ErrPartialList, listed)
}

// page asks the site's own search for one page of the wanted country's jobs, newest first.
func (p *Phenom) page(ctx context.Context, base string, b phenomBoard, from int) (phenomList, error) {
	selected := map[string][]string{}
	if p.country != "" {
		selected["country"] = []string{p.country}
	}
	body := map[string]any{
		"lang": b.language + "_" + b.country, "country": b.country, "deviceType": "desktop", "pageName": "search-results",
		"ddoKey": "refineSearch", "sortBy": "Most recent", "from": from, "size": phenomPageSize, "jobs": true, "counts": false,
		"all_fields": []string{"country"}, "siteType": "external", "keywords": "", "global": true, "selected_fields": selected,
	}

	var list phenomList
	if err := p.fetcher.PostJSON(ctx, base+"/widgets", body, &list); err != nil {
		return phenomList{}, err
	}
	// an answer without a count isn't an empty list: taking it for one would close every job
	if list.RefineSearch.TotalHits == nil {
		return phenomList{}, fmt.Errorf("%w: %s/widgets didn't answer the job search", ErrNotFound, base)
	}

	return list, nil
}

// record turns a listed job into a record; false when its page has to wait for a later crawl.
func (p *Phenom) record(
	ctx context.Context, base string, b phenomBoard, j phenomJob, known map[string]bool, budget *pageBudget,
) (JobRecord, bool, error) {
	if j.JobSeqNo == "" {
		return JobRecord{}, false, nil
	}

	page := fmt.Sprintf("%s/%s/%s/job/%s", base, b.country, b.language, url.PathEscape(j.JobSeqNo))
	locations := []string{j.CityStateCountry}
	if j.CityStateCountry == "" {
		locations = []string{j.Location}
	}
	if len(j.MultiLocation) > 1 {
		locations = append(locations, j.MultiLocation...)
	}
	record := JobRecord{
		ExternalId: j.JobSeqNo,
		Title:      j.Title,
		Department: j.Category,
		Locations:  uniqueNonEmpty(locations...),
		PostedAt:   parseTime([]string{phenomDate, time.RFC3339}, j.PostedDate),
		ApplyURL:   phenomApplyURL(j.ApplyURL, page),
	}

	if known[j.JobSeqNo] {
		record.KeepStoredDetails = true
		return record, true, nil
	}
	if !budget.take(ctx) {
		return JobRecord{}, false, nil
	}

	posting, err := p.fetcher.posting(ctx, page)
	if err != nil {
		if budget.skips(ctx, err) || errors.Is(err, errNoPosting) {
			return JobRecord{}, false, nil
		}
		return JobRecord{}, false, err
	}
	record.JdText = HTMLToText(posting.Description)
	record.ExperienceText = findExperience(record.JdText)
	record.WorkMode = posting.workMode(append(append([]string{}, record.Locations...), record.Title)...)

	return record, true, nil
}

// phenomApplyURL is where the form is. A Workday form's link is cut back to the job, as the Workday reader stores it.
func phenomApplyURL(applyURL, page string) string {
	if m := workdayApply.FindStringSubmatch(applyURL); m != nil {
		return m[1]
	}
	if strings.HasPrefix(applyURL, "https://") {
		return applyURL
	}

	return page
}

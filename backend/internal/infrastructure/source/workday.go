package source

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// workdayURL: https://{tenant}.wd5.myworkdayjobs.com/[en-US/]{site}; the board token is "{tenant}.wd5/{site}".
var workdayURL = regexp.MustCompile(`(?i)https?://([a-z0-9-]+)\.(wd\d+)\.myworkdayjobs\.com/(?:[a-z]{2}-[a-z]{2}/)?([a-z0-9_-]+)`)

// workdayPosted reads Workday's relative dates: "Posted Today", "Posted Yesterday", "Posted 3 Days Ago", "Posted 30+ Days Ago".
var workdayPosted = regexp.MustCompile(`(?i)posted\s+(today|yesterday|(\d+)\+?\s+days?\s+ago)`)

const (
	workdayPageSize = 20 // the most Workday returns per page
	workdayMaxPages = 150
)

// Workday reads a company's public Workday job site. Its list has titles and links but no descriptions,
// so descriptions are fetched one by one, only for jobs not seen before (IncrementalSource).
type Workday struct {
	fetcher   *Fetcher
	maxNew    int
	baseURLFn func(tenant, pod string) string // tests point this at a local server
}

func NewWorkday(fetcher *Fetcher, maxNewPerCrawl int) *Workday {
	return &Workday{
		fetcher: fetcher,
		maxNew:  maxNewPerCrawl,
		baseURLFn: func(tenant, pod string) string {
			return fmt.Sprintf("https://%s.%s.myworkdayjobs.com", tenant, pod)
		},
	}
}

func (w *Workday) ATS() atsenum.ATS { return atsenum.WORKDAY }

func (w *Workday) Detect(careersURL string) (string, bool) {
	m := workdayURL.FindStringSubmatch(careersURL)
	if m == nil {
		return "", false
	}

	// "wday" is the API path, not a site name
	if strings.EqualFold(m[3], "wday") {
		return "", false
	}

	return strings.ToLower(m[1]) + "." + strings.ToLower(m[2]) + "/" + m[3], true
}

type workdayBoard struct{ tenant, pod, site string }

func parseWorkdayToken(token string) (workdayBoard, error) {
	host, site, ok := strings.Cut(token, "/")
	tenant, pod, okHost := strings.Cut(host, ".")
	if !ok || !okHost || tenant == "" || pod == "" || site == "" {
		return workdayBoard{}, fmt.Errorf("%w: workday board %q should look like tenant.wd5/Site", ErrNotFound, token)
	}

	return workdayBoard{tenant: tenant, pod: pod, site: site}, nil
}

type workdayList struct {
	Total       int `json:"total"`
	JobPostings []struct {
		Title         string   `json:"title"`
		ExternalPath  string   `json:"externalPath"`
		LocationsText string   `json:"locationsText"`
		PostedOn      string   `json:"postedOn"`
		BulletFields  []string `json:"bulletFields"`
	} `json:"jobPostings"`
}

type workdayDetail struct {
	JobPostingInfo struct {
		Title               string   `json:"title"`
		JobDescription      string   `json:"jobDescription"`
		Location            string   `json:"location"`
		AdditionalLocations []string `json:"additionalLocations"`
		StartDate           string   `json:"startDate"`
		TimeType            string   `json:"timeType"`
		ExternalURL         string   `json:"externalUrl"`
		RemoteType          string   `json:"remoteType"`
	} `json:"jobPostingInfo"`
}

func (w *Workday) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	return w.FetchJobsKnowing(ctx, company, nil)
}

func (w *Workday) FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	board, err := parseWorkdayToken(token)
	if err != nil {
		return nil, err
	}

	base := w.baseURLFn(board.tenant, board.pod)
	api := fmt.Sprintf("%s/wday/cxs/%s/%s", base, board.tenant, board.site)
	now := time.Now()

	records := []JobRecord{}
	fetched, total := 0, 0
	detailsPaused := false

	for page := range workdayMaxPages {
		var list workdayList
		body := map[string]any{"appliedFacets": map[string]any{}, "limit": workdayPageSize, "offset": page * workdayPageSize, "searchText": ""}
		if err := w.fetcher.PostJSON(ctx, api+"/jobs", body, &list); err != nil {
			return nil, err
		}
		// Workday reports the total on the first page only (later pages say 0)
		if page == 0 {
			total = list.Total
		}

		for _, j := range list.JobPostings {
			if j.ExternalPath == "" {
				continue
			}

			record := JobRecord{
				ExternalId: j.ExternalPath,
				Title:      j.Title,
				PostedAt:   workdayPostedAt(j.PostedOn, now),
				ApplyURL:   fmt.Sprintf("%s/en-US/%s%s", base, board.site, j.ExternalPath),
			}

			switch {
			case known[j.ExternalPath]:
				record.KeepStoredDetails = true
			case fetched < w.maxNew && !detailsPaused && w.fetcher.HasTimeForDetails(ctx):
				fetched++
				err := w.addDetails(ctx, api, j.ExternalPath, &record)
				switch {
				case err == nil:
				case IsBusy(err):
					// Workday asks us to slow down: keep reading the list (it tells which jobs closed) and read the
					// remaining descriptions on a later crawl
					detailsPaused = true
					continue
				case errors.Is(err, ErrNotFound):
					continue // the job closed between the list and its page
				default:
					return nil, err
				}
			default:
				continue // a new job past this crawl's budget: read it on a later crawl
			}

			records = append(records, record)
		}

		if len(list.JobPostings) < workdayPageSize || (page+1)*workdayPageSize >= total {
			break
		}
	}

	return records, nil
}

func (w *Workday) addDetails(ctx context.Context, api string, externalPath string, r *JobRecord) error {
	var d workdayDetail
	if err := w.fetcher.GetJSON(ctx, api+externalPath, &d); err != nil {
		return err
	}

	info := d.JobPostingInfo
	text := CleanText(info.JobDescription)
	locations := uniqueNonEmpty(append([]string{info.Location}, info.AdditionalLocations...)...)

	r.JdText = text
	r.Locations = locations
	r.WorkMode = guessWorkMode(info.RemoteType, append(append([]string{}, locations...), r.Title)...)
	r.ExperienceText = findExperience(text)
	if t := parseTime([]string{time.DateOnly}, info.StartDate); t != nil {
		r.PostedAt = t
	}
	if info.ExternalURL != "" {
		r.ApplyURL = info.ExternalURL
	}

	return nil
}

// workdayPostedAt turns "Posted 3 Days Ago" into a date; "30+ Days Ago" counts as 30.
func workdayPostedAt(text string, now time.Time) *time.Time {
	m := workdayPosted.FindStringSubmatch(text)
	if m == nil {
		return nil
	}

	days := 0
	switch strings.ToLower(m[1]) {
	case "today":
	case "yesterday":
		days = 1
	default:
		days, _ = strconv.Atoi(m[2])
	}

	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -days)

	return &day
}

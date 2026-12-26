package source

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
)

// workdayURL: https://{tenant}.wd5.myworkdayjobs.com/[en-US/]{site}; the board token is "{tenant}.wd5/{site}".
var workdayURL = regexp.MustCompile(`(?i)https?://([a-z0-9-]+)\.(wd\d+)\.myworkdayjobs\.com/(?:[a-z]{2}-[a-z]{2}/)?([a-z0-9_-]+)`)

// workdayPosted reads Workday's relative dates: "Posted Today", "Posted Yesterday", "Posted 3 Days Ago", "Posted 30+ Days Ago".
var workdayPosted = regexp.MustCompile(`(?i)posted\s+(today|yesterday|(\d+)\+?\s+days?\s+ago)`)

const (
	workdayPageSize = 20 // the most Workday returns per page
	workdayOldDays  = 30 // "Posted 30+ Days Ago" is the oldest age Workday tells apart
)

// Workday reads a company's public Workday job site. Its list has titles and links but no descriptions,
// so descriptions are fetched one by one, only for jobs not seen before (IncrementalSource). Employers list jobs
// worldwide, thousands at 20 a page, so only one country's are asked for (Workday's own location filter).
type Workday struct {
	fetcher   *Fetcher
	maxNew    int
	maxPages  int
	country   string                          // read only this country's jobs; "" = all
	baseURLFn func(tenant, pod string) string // tests point this at a local server
}

func NewWorkday(fetcher *Fetcher, maxNewPerCrawl int, maxPages int, country string) *Workday {
	return &Workday{
		fetcher:  fetcher,
		maxNew:   maxNewPerCrawl,
		maxPages: maxPages,
		country:  country,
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
	Facets []workdayFacet `json:"facets"`
}

// workdayFacet is one filter of the list. Its values are choices (an id), or, in a group like "Locations", more facets.
type workdayFacet struct {
	Parameter  string         `json:"facetParameter"`
	Descriptor string         `json:"descriptor"`
	ID         string         `json:"id"`
	Values     []workdayFacet `json:"values"`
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

	crawl := workdayCrawl{w: w, api: api, site: fmt.Sprintf("%s/en-US/%s", base, board.site), known: known, now: now}
	list, applied, err := w.firstPage(ctx, api)
	if err != nil {
		return nil, err
	}
	total := list.Total // Workday reports it on the first page only (later pages say 0)

	for page := 1; ; page++ {
		allOld, err := crawl.read(ctx, list)
		if err != nil {
			return nil, err
		}
		if len(list.JobPostings) < workdayPageSize || page*workdayPageSize >= total {
			return crawl.records, nil
		}
		// newest first: past a page of month-old jobs, or the page limit, the rest is left unread; while stored jobs
		// haven't come up yet it reads on, so an old job that is still published isn't taken for closed
		if allOld && crawl.knownSeen >= len(known) || page >= w.maxPages {
			return crawl.records, fmt.Errorf("%w: %d of %d jobs read", ErrPartialList, page*workdayPageSize, total)
		}

		if list, err = w.page(ctx, api, applied, page); err != nil {
			if len(crawl.records) > 0 && (IsBusy(err) || errors.Is(err, ErrChallenged) || !w.fetcher.HasTimeForDetails(ctx)) {
				return crawl.records, fmt.Errorf("%w: page %d: %w", ErrPartialList, page+1, err)
			}
			return nil, err
		}
	}
}

// workdayCrawl collects one crawl's jobs.
type workdayCrawl struct {
	w       *Workday
	api     string
	site    string
	known   map[string]bool
	now     time.Time
	records []JobRecord
	fetched int
	// knownSeen counts the stored jobs met on the list so far
	knownSeen int
	paused    bool // no more job pages this crawl: only the list is read, which tells what is still open
}

// read adds a list page's jobs: known ones as they are, new ones with their page while the budget lasts (the rest
// wait for a later crawl). It reports whether every job on the page is over a month old.
func (c *workdayCrawl) read(ctx context.Context, list workdayList) (bool, error) {
	allOld := len(list.JobPostings) > 0
	for _, j := range list.JobPostings {
		if j.ExternalPath == "" {
			continue
		}

		record := JobRecord{
			ExternalId: j.ExternalPath,
			Title:      j.Title,
			PostedAt:   workdayPostedAt(j.PostedOn, c.now),
			ApplyURL:   c.site + j.ExternalPath,
		}
		old := record.PostedAt != nil && c.now.Sub(*record.PostedAt) >= workdayOldDays*hoursPerDay*time.Hour
		allOld = allOld && old

		if c.known[j.ExternalPath] {
			record.KeepStoredDetails = true
			c.knownSeen++
			c.records = append(c.records, record)
			continue
		}
		// nobody is matched to a month-old job, so its page isn't worth a request
		if old || c.paused || c.fetched >= c.w.maxNew || !c.w.fetcher.HasTimeForDetails(ctx) {
			continue
		}

		c.fetched++
		err := c.w.addDetails(ctx, c.api, j.ExternalPath, &record)
		switch {
		case err == nil:
			c.records = append(c.records, record)
		case errors.Is(err, ErrNotFound): // it closed between the list and its page
		case IsBusy(err) || errors.Is(err, ErrChallenged) || !c.w.fetcher.HasTimeForDetails(ctx):
			c.paused = true
		default:
			return false, err
		}
	}

	return allOld, nil
}

func (w *Workday) page(ctx context.Context, api string, applied map[string][]string, page int) (workdayList, error) {
	var list workdayList
	body := map[string]any{"appliedFacets": applied, "limit": workdayPageSize, "offset": page * workdayPageSize, "searchText": ""}

	return list, w.fetcher.PostJSON(ctx, api+"/jobs", body, &list)
}

// firstPage reads the list's first page and, when the site has jobs outside the wanted country, asks again for that
// country only. It returns the filter to read the other pages with. A site whose locations are all elsewhere gives an
// empty list; one whose locations can't be told apart is read as it is.
func (w *Workday) firstPage(ctx context.Context, api string) (workdayList, map[string][]string, error) {
	none := map[string][]string{}
	list, err := w.page(ctx, api, none, 0)
	if err != nil || w.country == "" {
		return list, none, err
	}

	applied, hasLocations := workdayCountryFilter(list.Facets, w.country)
	switch {
	case len(applied) > 0:
		list, err = w.page(ctx, api, applied, 0)
		return list, applied, err
	case hasLocations:
		return workdayList{}, none, nil
	default:
		return list, none, nil
	}
}

// workdayCountryFilter picks the filter for a country: the country itself where the site offers it, else every office
// that lies in it ("Pune, India", "Bengaluru"). hasLocations says whether the site offers any location filter.
func workdayCountryFilter(facets []workdayFacet, country string) (applied map[string][]string, hasLocations bool) {
	offices, whole := map[string][]string{}, map[string][]string{}

	var walk func(facets []workdayFacet)
	walk = func(facets []workdayFacet) {
		for _, f := range facets {
			if !strings.HasPrefix(strings.ToLower(f.Parameter), "location") {
				continue
			}
			for _, v := range f.Values {
				if v.Parameter != "" { // a group: its values are filters of their own
					walk([]workdayFacet{v})
					continue
				}
				if v.ID == "" {
					continue
				}
				hasLocations = true
				// an office can be called just "India" too: only a list of countries or regions means all of it
				if strings.EqualFold(strings.TrimSpace(v.Descriptor), country) && !strings.EqualFold(f.Parameter, "locations") {
					if len(whole) == 0 {
						whole[f.Parameter] = []string{v.ID}
					}
					continue
				}
				if inCountry(v.Descriptor, country) {
					offices[f.Parameter] = append(offices[f.Parameter], v.ID)
				}
			}
		}
	}

	walk(facets)
	if len(whole) > 0 {
		return whole, true
	}
	// filters of different kinds are combined with AND: use only the one naming the most offices
	best := ""
	for p, ids := range offices {
		if len(ids) > len(offices[best]) || len(ids) == len(offices[best]) && p < best {
			best = p
		}
	}
	if best == "" {
		return nil, hasLocations
	}

	return map[string][]string{best: offices[best]}, true
}

// inCountry reports whether an office's name lies in the country: by name, or, for India, by city or state.
func inCountry(office string, country string) bool {
	for _, word := range strings.FieldsFunc(office, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if strings.EqualFold(word, country) {
			return true
		}
	}

	return strings.EqualFold(country, "India") && place.Read([]string{office}, "").InIndia()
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

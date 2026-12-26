package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
)

func TestWorkdayDetect(t *testing.T) {
	w := NewWorkday(nil, 5, 150, "")
	for u, want := range map[string]string{
		"https://nvidia.wd5.myworkdayjobs.com/en-US/NVIDIAExternalCareerSite":  "nvidia.wd5/NVIDIAExternalCareerSite",
		"https://Salesforce.wd12.myworkdayjobs.com/External_Career_Site/job/x": "salesforce.wd12/External_Career_Site",
		"https://acme.wd1.myworkdayjobs.com/wday/cxs/acme/Careers/jobs":        "",
		"https://boards.greenhouse.io/acme":                                    "",
	} {
		got, ok := w.Detect(u)
		if got != want || ok != (want != "") {
			t.Errorf("Detect(%q) = %q %t, want %q", u, got, ok, want)
		}
	}
}

func TestWorkdayPostedAt(t *testing.T) {
	now := time.Date(2026, 10, 7, 15, 0, 0, 0, time.UTC)
	for text, days := range map[string]int{"Posted Today": 0, "Posted Yesterday": 1, "Posted 3 Days Ago": 3, "Posted 30+ Days Ago": 30} {
		got := workdayPostedAt(text, now)
		want := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -days)
		if got == nil || !got.Equal(want) {
			t.Errorf("%q = %v, want %v", text, got, want)
		}
	}
	if workdayPostedAt("Posted sometime", now) != nil {
		t.Error("unknown text should give no date")
	}
}

func TestWorkdayFetchesDetailsOnlyForNewJobs(t *testing.T) {
	list, err := os.ReadFile("testdata/workday_jobs.json")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("testdata/workday_job.json")
	if err != nil {
		t.Fatal(err)
	}

	details := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case r.Method == http.MethodPost && r.URL.Path == "/wday/cxs/nvidia/NVIDIAExternalCareerSite/jobs":
			_, _ = w.Write(list)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/wday/cxs/nvidia/NVIDIAExternalCareerSite/job/"):
			details++
			_, _ = w.Write(detail)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	wd := NewWorkday(testFetcher(), 1, 150, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	token := "nvidia.wd5/NVIDIAExternalCareerSite"
	company := entity.Company{BoardToken: &token}

	// the first job is already stored; of the two new ones only one fits this crawl's budget
	known := map[string]bool{"/job/Israel-Raanana/QA-and-Automation-Engineer_JR2024858-1": true}
	records, err := wd.FetchJobsKnowing(context.Background(), company, known)
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 2 || details != 1 {
		t.Fatalf("records %d, detail requests %d; want 2 and 1", len(records), details)
	}
	if !records[0].KeepStoredDetails || records[0].JdText != "" {
		t.Errorf("a known job keeps its stored details: %+v", records[0])
	}

	fresh := records[1]
	if fresh.KeepStoredDetails || len(fresh.JdText) < 200 || len(fresh.Locations) == 0 || fresh.PostedAt == nil ||
		!strings.HasPrefix(fresh.ApplyURL, "https://") {
		t.Errorf("new job = %+v", fresh)
	}
}

func TestWorkdayPagesPastTheFirst(t *testing.T) {
	const jobs = 45
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		var req struct {
			Offset int `json:"offset"`
			Limit  int `json:"limit"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		resp := workdayList{}
		if req.Offset == 0 {
			resp.Total = jobs // only the first page says how many there are
		}
		for i := req.Offset; i < jobs && i < req.Offset+req.Limit; i++ {
			resp.JobPostings = append(resp.JobPostings, struct {
				Title         string   `json:"title"`
				ExternalPath  string   `json:"externalPath"`
				LocationsText string   `json:"locationsText"`
				PostedOn      string   `json:"postedOn"`
				BulletFields  []string `json:"bulletFields"`
			}{Title: "Engineer", ExternalPath: fmt.Sprintf("/job/x_%d", i), PostedOn: "Posted Today"})
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	wd := NewWorkday(testFetcher(), 0, 150, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	token := "acme.wd1/Careers"

	known := map[string]bool{}
	for i := range jobs {
		known[fmt.Sprintf("/job/x_%d", i)] = true
	}
	records, err := wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, known)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != jobs {
		t.Errorf("read %d jobs over the pages, want %d", len(records), jobs)
	}
}

func TestWorkdayKeepsTheListWhenJobPagesAreBusyOrGone(t *testing.T) {
	list, err := os.ReadFile("testdata/workday_jobs.json")
	if err != nil {
		t.Fatal(err)
	}

	details := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case r.Method == http.MethodPost:
			_, _ = w.Write(list)
		default:
			details++
			if details == 1 {
				http.NotFound(w, r) // closed between the list and its page
				return
			}
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer srv.Close()

	wd := NewWorkday(NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 5 << 20,
		BusyRetries: 0, BusyMinRate: 50,
	}), 10, 150, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	token := "nvidia.wd5/NVIDIAExternalCareerSite"

	known := map[string]bool{"/job/Israel-Raanana/QA-and-Automation-Engineer_JR2024858-1": true}
	records, err := wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, known)
	if err != nil {
		t.Fatalf("a busy or missing job page must not fail the crawl: %v", err)
	}

	// the known job is still listed (so it isn't closed); the new ones wait for a later crawl
	if len(records) != 1 || !records[0].KeepStoredDetails {
		t.Errorf("records = %+v, want only the known job", records)
	}
	if details != 2 {
		t.Errorf("job page requests = %d, want 2 (one gone, one busy, then no more)", details)
	}
}

func TestWorkdayListErrorsStillFailTheCrawl(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	wd := NewWorkday(testFetcher(), 10, 150, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	token := "nvidia.wd5/NVIDIAExternalCareerSite"

	// a list read only in part would make unseen jobs look closed, so it must fail instead
	if _, err := wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, nil); !IsBusy(err) {
		t.Errorf("err = %v, want the busy answer", err)
	}
}

func TestWorkdayCountryFilter(t *testing.T) {
	read := func(raw string) []workdayFacet {
		var f []workdayFacet
		if err := json.Unmarshal([]byte(raw), &f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	cases := map[string]struct {
		facets  string
		want    string
		located bool
	}{
		"the country itself, inside a group": {
			`[{"facetParameter":"jobFamilyGroup","values":[{"descriptor":"India","id":"x"}]},
			{"facetParameter":"locationMainGroup","values":[
				{"facetParameter":"locations","values":[{"descriptor":"India, Pune","id":"p"}]},
				{"facetParameter":"locationHierarchy1","values":[{"descriptor":"United States","id":"us"},{"descriptor":"India","id":"in"}]}]}]`,
			"map[locationHierarchy1:[in]]", true,
		},
		"an office called just India is one office": {
			`[{"facetParameter":"locations","values":[{"descriptor":"India","id":"o"},{"descriptor":"Bengaluru, India","id":"b"}]},
			{"facetParameter":"locationCountry","values":[{"descriptor":"India","id":"in"}]}]`,
			"map[locationCountry:[in]]", true,
		},
		"every office in it": {
			`[{"facetParameter":"locationMainGroup","values":[{"facetParameter":"locations","values":[
			{"descriptor":"Pune, India","id":"p"},{"descriptor":"Bengaluru","id":"b"},{"descriptor":"Indianapolis, Indiana","id":"i"}]}]}]`,
			"map[locations:[p b]]", true,
		},
		"none in it":          {`[{"facetParameter":"locations","values":[{"descriptor":"Austin, Texas","id":"a"}]}]`, "map[]", true},
		"no location filters": {`[{"facetParameter":"timeType","values":[{"descriptor":"Full time","id":"f"}]}]`, "map[]", false},
	}
	for name, c := range cases {
		got, located := workdayCountryFilter(read(c.facets), "India")
		if fmt.Sprint(got) != c.want || located != c.located {
			t.Errorf("%s: %v %v, want %s %v", name, got, located, c.want, c.located)
		}
	}
}

// Asked to slow down in the middle of a long list, the jobs read so far come back, marked as a part of the list.
func TestWorkdayKeepsWhatItReadWhenTheListIsCutShort(t *testing.T) {
	pages := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		if pages++; pages > 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		jobs := []string{}
		for i := range workdayPageSize {
			jobs = append(jobs, fmt.Sprintf(`{"title":"Engineer","externalPath":"/job/%d","postedOn":"Posted Today"}`, i))
		}
		_, _ = fmt.Fprintf(w, `{"total":60,"jobPostings":[%s]}`, strings.Join(jobs, ","))
	}))
	defer srv.Close()

	known := map[string]bool{}
	for i := range workdayPageSize {
		known[fmt.Sprintf("/job/%d", i)] = true
	}
	token := "nvidia.wd5/NVIDIAExternalCareerSite"
	wd := NewWorkday(testFetcher(), 0, 10, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	records, err := wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, known)
	if !errors.Is(err, ErrPartialList) || len(records) != workdayPageSize {
		t.Errorf("records %d, err %v; want the first page and a partial list", len(records), err)
	}

	// a page limit cuts the list the same way
	pages = 0
	wd = NewWorkday(testFetcher(), 0, 1, "")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	if records, err = wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, known); !errors.Is(err, ErrPartialList) ||
		len(records) != workdayPageSize {
		t.Errorf("page limit: records %d, err %v", len(records), err)
	}
}

// A "prove you are human" answer is a refusal: one request, no retries.
func TestAHumanCheckIsNotRetried(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		asked++
		w.Header().Set("Cf-Mitigated", "challenge")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	f := NewFetcher(FetcherConfig{UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 1 << 20, BusyRetries: 3})
	wd := NewWorkday(f, 1, 10, "India")
	wd.baseURLFn = func(string, string) string { return srv.URL }
	token := "nvidia.wd5/NVIDIAExternalCareerSite"
	if _, err := wd.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, nil); !errors.Is(err, ErrChallenged) || asked != 1 {
		t.Errorf("err %v after %d requests, want ErrChallenged after 1", err, asked)
	}
}

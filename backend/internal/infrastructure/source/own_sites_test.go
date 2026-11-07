package source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
)

// routeServer serves captured responses by path; a path missing from routes answers 403 (an API the site
// doesn't offer). It counts requests per path and keeps the last query string seen for each.
type routeServer struct {
	*httptest.Server
	hits    map[string]int
	queries map[string]string
}

func newRouteServer(t *testing.T, routes map[string]string) *routeServer {
	t.Helper()

	files := map[string][]byte{}
	for path, file := range routes {
		data, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = data
	}

	rs := &routeServer{hits: map[string]int{}, queries: map[string]string{}}
	rs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}

		rs.hits[r.URL.Path]++
		rs.queries[r.URL.Path] = r.URL.RawQuery

		data, ok := files[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message": "Not authorized for PCSX"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
	t.Cleanup(rs.Close)

	return rs
}

func TestAmazonFixture(t *testing.T) {
	srv := newRouteServer(t, map[string]string{"/en/search.json": "amazon_jobs.json"})

	a := NewAmazon(testFetcher(), "India")
	a.baseURL = srv.URL

	records, err := a.FetchJobs(context.Background(), company("amazon"))
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 2)

	if q := srv.queries["/en/search.json"]; !strings.Contains(q, "normalized_country_code%5B%5D=IND") {
		t.Errorf("country filter missing from %q", q)
	}
	for _, r := range records {
		if !strings.HasPrefix(r.ApplyURL, srv.URL+"/en/jobs/") || !strings.Contains(r.JdText, "Basic qualifications") {
			t.Errorf("job %s: apply url %q or qualifications missing", r.ExternalId, r.ApplyURL)
		}
	}
}

func TestEightfoldReadsDetailsOnlyForNewJobs(t *testing.T) {
	srv := newRouteServer(t, map[string]string{
		"/api/pcsx/search":           "eightfold_search.json",
		"/api/pcsx/position_details": "eightfold_position.json",
	})

	e := NewEightfold(testFetcher(), 1, "India")
	e.baseURLFn = func(string) string { return srv.URL }
	token := "careers.qualcomm.com/qualcomm.com"

	// the second job is stored; of the two new ones only one fits this crawl's budget
	records, err := e.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, map[string]bool{"446718572200": true})
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 2 || srv.hits["/api/pcsx/position_details"] != 1 {
		t.Fatalf("records = %d, detail reads = %d; want 2 and 1", len(records), srv.hits["/api/pcsx/position_details"])
	}

	fresh, kept := records[0], records[1]
	if fresh.ExternalId != "446718568444" || len(fresh.JdText) < 200 || fresh.PostedAt == nil ||
		fresh.ApplyURL != srv.URL+"/careers/job/446718568444" || len(fresh.Locations) == 0 {
		t.Errorf("new job = %+v", fresh)
	}
	if !kept.KeepStoredDetails || kept.JdText != "" {
		t.Errorf("stored job should keep its details: %+v", kept)
	}
	if q := srv.queries["/api/pcsx/search"]; !strings.Contains(q, "domain=qualcomm.com") || !strings.Contains(q, "location=India") {
		t.Errorf("search query = %q", q)
	}
}

func TestEightfoldFallsBackToTheOlderAPI(t *testing.T) {
	srv := newRouteServer(t, map[string]string{
		"/api/apply/v2/jobs":              "eightfold_v2_jobs.json",
		"/api/apply/v2/jobs/790318866949": "eightfold_v2_job.json",
		"/api/apply/v2/jobs/790318865052": "eightfold_v2_job.json",
	})

	e := NewEightfold(testFetcher(), 10, "India")
	e.baseURLFn = func(string) string { return srv.URL }
	token := "explore.jobs.netflix.net/netflix.com"

	records, err := e.FetchJobs(context.Background(), entity.Company{BoardToken: &token})
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	for _, r := range records {
		if len(r.JdText) < 200 || r.PostedAt == nil || !strings.HasPrefix(r.ApplyURL, "https://explore.jobs.netflix.net/careers/job/") {
			t.Errorf("job = %+v", r)
		}
	}
}

func TestOracleFixture(t *testing.T) {
	srv := newRouteServer(t, map[string]string{
		oracleAPI + "/recruitingCEJobRequisitions":       "oracle_jobs.json",
		oracleAPI + "/recruitingCEJobRequisitionDetails": "oracle_job.json",
	})

	o := NewOracle(testFetcher(), 10, "India")
	o.baseURLFn = func(string) string { return srv.URL }
	token := "eeho.fa.us2.oraclecloud.com/CX_45001"

	records, err := o.FetchJobs(context.Background(), entity.Company{BoardToken: &token})
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 3)

	if q := srv.queries[oracleAPI+"/recruitingCEJobRequisitions"]; !strings.Contains(q, "findReqs;siteNumber=CX_45001,limit=25,offset=0") ||
		!strings.Contains(q, ",location=India") {
		t.Errorf("finder = %q", q)
	}
	if want := srv.URL + "/hcmUI/CandidateExperience/en/sites/CX_45001/job/346858"; records[0].ApplyURL != want {
		t.Errorf("apply url = %q, want %q", records[0].ApplyURL, want)
	}
}

func TestKekaFixture(t *testing.T) {
	srv := newRouteServer(t, map[string]string{"/careers/api/jobs/default/active": "keka_jobs.json"})

	k := NewKeka(testFetcher())
	k.baseURLFn = func(string) string { return srv.URL }

	records, err := k.FetchJobs(context.Background(), company("wingify"))
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 3)

	if want := srv.URL + "/careers/jobdetails/144029"; records[0].ApplyURL != want || records[0].ExperienceText != "0 - 1 year" {
		t.Errorf("first job: apply url %q, experience %q", records[0].ApplyURL, records[0].ExperienceText)
	}
	if records[0].SalaryMax != nil {
		t.Error("a salary range with no amounts should give no salary")
	}
}

func TestKekaTenantThatLeftIsNotFound(t *testing.T) {
	// a Keka tenant that left redirects its API to a "tenant not found" page that starts with a byte order mark
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			http.NotFound(w, r)
		case "/careers/Content/TenantNotFound.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("\xef\xbb\xbf<!DOCTYPE html>\r\n<html><body>Not found</body></html>"))
		default:
			http.Redirect(w, r, "/careers/Content/TenantNotFound.html", http.StatusFound)
		}
	}))
	defer srv.Close()

	k := NewKeka(testFetcher())
	k.baseURLFn = func(string) string { return srv.URL }

	if _, err := k.FetchJobs(context.Background(), company("dhan")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestEightfoldStopsReadingPagesNearTheDeadline(t *testing.T) {
	srv := newRouteServer(t, map[string]string{
		"/api/pcsx/search":           "eightfold_search.json",
		"/api/pcsx/position_details": "eightfold_position.json",
	})

	f := testFetcher()
	f.cfg.DetailReserve = time.Hour
	e := NewEightfold(f, 10, "India")
	e.baseURLFn = func(string) string { return srv.URL }
	token := "careers.qualcomm.com/qualcomm.com"

	// less than DetailReserve is left: the list is read, new jobs wait for the next crawl, stored ones are kept
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	records, err := e.FetchJobsKnowing(ctx, entity.Company{BoardToken: &token}, map[string]bool{"446718572200": true})
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 1 || !records[0].KeepStoredDetails || srv.hits["/api/pcsx/position_details"] != 0 {
		t.Fatalf("records = %+v, detail reads = %d; want only the stored job and no page reads",
			records, srv.hits["/api/pcsx/position_details"])
	}
}

func TestKekaDetectAndValues(t *testing.T) {
	k := NewKeka(nil)
	for u, want := range map[string]string{
		"https://wingify.keka.com/careers/":              "wingify",
		"https://Dhan.keka.com/careers/jobdetails/12345": "dhan",
		"https://www.keka.com/careers":                   "",
		"https://keka.com/careers":                       "",
	} {
		if got, ok := k.Detect(u); got != want || ok != (want != "") {
			t.Errorf("Detect(%q) = %q %t, want %q", u, got, ok, want)
		}
	}

	if got := kekaExperience("2-4"); got != "2-4 years" {
		t.Errorf("kekaExperience(2-4) = %q", got)
	}
	if got := kekaExperience("3+ Years"); got != "3+ Years" {
		t.Errorf("kekaExperience keeps a unit, got %q", got)
	}

	for _, c := range []struct {
		low, high float64
		currency  string
		period    int
		wantHigh  float64
		wantUnit  string
	}{
		{3.6, 4.8, "INR", 4, 480000, "YEAR"},         // lakhs
		{45000, 55000, "INR", 3, 55000, "MONTH"},     // a monthly amount
		{15000, 20000, "INR", 0, 20000, "MONTH"},     // period not set
		{800000, 1000000, "INR", 3, 1000000, "YEAR"}, // a yearly amount marked monthly
		{5000, 7000, "AED", 3, 7000, "MONTH"},        // other currencies keep their code
		{100000, 120000, "USD", 0, 0, ""},            // …and give nothing without one
	} {
		_, high, _, unit := kekaSalary(c.low, c.high, c.currency, c.period)
		got := 0.0
		if high != nil {
			got = *high
		}
		if got != c.wantHigh || unit != c.wantUnit {
			t.Errorf("kekaSalary(%v, %v, %s, %d) = %v %s, want %v %s", c.low, c.high, c.currency, c.period, got, unit, c.wantHigh, c.wantUnit)
		}
	}
}

package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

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

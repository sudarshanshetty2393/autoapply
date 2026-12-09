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
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

func testFetcher() *Fetcher {
	return NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 5 << 20,
	})
}

// fixtureServer serves a captured API response for any path.
func fixtureServer(t *testing.T, file string) *httptest.Server {
	t.Helper()

	data, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)

	return srv
}

func company(token string) entity.Company {
	return entity.Company{Name: "Test", BoardToken: &token}
}

func checkRecords(t *testing.T, records []JobRecord, want int) {
	t.Helper()

	if len(records) != want {
		t.Fatalf("records = %d, want %d", len(records), want)
	}

	for _, r := range records {
		if r.ExternalId == "" || r.Title == "" || r.ApplyURL == "" || len(r.Locations) == 0 || r.PostedAt == nil {
			t.Errorf("incomplete record: %+v", r)
		}
		if len(r.JdText) < 200 || strings.Contains(r.JdText, "<p>") || strings.Contains(r.JdText, "&lt;") {
			t.Errorf("job %s: JD text not clean (%d chars): %.120q", r.ExternalId, len(r.JdText), r.JdText)
		}
	}
}

func TestGreenhouseFixture(t *testing.T) {
	g := NewGreenhouse(testFetcher())
	g.baseURL = fixtureServer(t, "greenhouse_jobs.json").URL

	records, err := g.FetchJobs(context.Background(), company("razorpay"))
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 3)
}

func TestLeverFixture(t *testing.T) {
	l := NewLever(testFetcher())
	l.baseURL = fixtureServer(t, "lever_postings.json").URL

	records, err := l.FetchJobs(context.Background(), company("meesho"))
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 3)

	for _, r := range records {
		if r.WorkMode == "" {
			t.Errorf("lever workplaceType should give a work mode: %+v", r.Title)
		}
	}
}

func TestAshbyFixture(t *testing.T) {
	a := NewAshby(testFetcher())
	a.baseURL = fixtureServer(t, "ashby_jobs.json").URL

	records, err := a.FetchJobs(context.Background(), company("supabase"))
	if err != nil {
		t.Fatal(err)
	}

	checkRecords(t, records, 3)
}

func TestMissingBoardIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	g := NewGreenhouse(testFetcher())
	g.baseURL = srv.URL

	if _, err := g.FetchJobs(context.Background(), company("gone")); err == nil || !strings.Contains(err.Error(), "board not found") {
		t.Errorf("err = %v", err)
	}
}

func TestDetectURL(t *testing.T) {
	r := NewRegistry(testFetcher(), Settings{MaxDetailsPerCrawl: 10})

	cases := map[string]struct {
		ats   atsenum.ATS
		token string
	}{
		"https://boards.greenhouse.io/stripe":                                      {atsenum.GREENHOUSE, "stripe"},
		"https://job-boards.greenhouse.io/razorpaysoftwareprivatelimited/jobs/123": {atsenum.GREENHOUSE, "razorpaysoftwareprivatelimited"},
		"https://boards.greenhouse.io/embed/job_board?for=gitlab":                  {atsenum.GREENHOUSE, "gitlab"},
		"https://jobs.lever.co/meesho":                                             {atsenum.LEVER, "meesho"},
		"https://jobs.lever.co/cred/abc-123/apply":                                 {atsenum.LEVER, "cred"},
		"https://jobs.ashbyhq.com/supabase":                                        {atsenum.ASHBY, "supabase"},
		"https://acme.wd5.myworkdayjobs.com/en-US/careers":                         {atsenum.WORKDAY, "acme.wd5/careers"},
		"https://acme.darwinbox.in/ms/candidate/careers":                           {atsenum.DARWINBOX, ""},
		"https://wingify.keka.com/careers/":                                        {atsenum.KEKA, "wingify"},
		"https://www.amazon.jobs/en/search?country=IND":                            {atsenum.AMAZON, "amazon"},
		"https://careers.qualcomm.com/careers?domain=qualcomm.com&location=India":  {atsenum.EIGHTFOLD, "careers.qualcomm.com/qualcomm.com"},
		"https://eeho.fa.us2.oraclecloud.com/hcmUI/CandidateExperience/en/sites/CX_45001/jobs": {
			atsenum.ORACLE_HCM, "eeho.fa.us2.oraclecloud.com/CX_45001",
		},
	}

	for u, want := range cases {
		got, ok := r.DetectURL(u)
		if !ok || got.ATS != want.ats || got.BoardToken != want.token {
			t.Errorf("DetectURL(%s) = %+v %v, want %+v", u, got, ok, want)
		}
	}

	if _, ok := r.DetectURL("https://example.com/careers"); ok {
		t.Error("unknown site should not be detected from the URL")
	}
}

func TestDetectFromPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/careers":
			_, _ = w.Write([]byte(`<html><body><h1>Join us</h1>
				<div id="grnhse_app"></div>
				<script src="https://boards.greenhouse.io/embed/job_board/js?for=acmeinc"></script></body></html>`))
		case "/jobs":
			_, _ = w.Write([]byte(`<html><a href="https://jobs.lever.co/acme">Open roles</a></html>`))
		default:
			_, _ = w.Write([]byte(`<html><p>No jobs here</p></html>`))
		}
	}))
	defer srv.Close()

	r := NewRegistry(testFetcher(), Settings{MaxDetailsPerCrawl: 10})

	d, err := r.Detect(context.Background(), srv.URL+"/careers")
	if err != nil || d.ATS != atsenum.GREENHOUSE || d.BoardToken != "acmeinc" {
		t.Errorf("embed detection = %+v %v", d, err)
	}

	d, _ = r.Detect(context.Background(), srv.URL+"/jobs")
	if d.ATS != atsenum.LEVER || d.BoardToken != "acme" {
		t.Errorf("link detection = %+v", d)
	}

	d, _ = r.Detect(context.Background(), srv.URL+"/about")
	if d.ATS != atsenum.UNKNOWN {
		t.Errorf("plain page = %+v", d)
	}
}

func TestRobotsAndCrawlDelay(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private\nCrawl-delay: 2\n"))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	f := NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10,
		MaxBodyBytes: 1 << 20, RespectRobots: true,
	})

	var out map[string]any
	if err := f.GetJSON(context.Background(), srv.URL+"/private/x", &out); err == nil || !strings.Contains(err.Error(), "robots") {
		t.Errorf("disallowed path err = %v", err)
	}

	if err := f.GetJSON(context.Background(), srv.URL+"/public", &out); err != nil {
		t.Errorf("allowed path err = %v", err)
	}

	host := strings.TrimPrefix(srv.URL, "http://")
	if got := f.limiter(host).Limit(); float64(got) > 0.5 {
		t.Errorf("crawl-delay 2s should cap the rate at 0.5/s, got %v", got)
	}
}

func TestBusySlowdownHasAFloorAndRecovers(t *testing.T) {
	f := NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 1 << 20,
		BusyMinRate: 10, BusyRecover: time.Hour,
	})
	host := "busy.example"

	for range 20 {
		f.halveRate(host)
	}
	if got := f.limiter(host).Limit(); float64(got) != 10 {
		t.Errorf("busy answers should stop slowing at BusyMinRate 10, got %v", got)
	}

	// an hour without a busy answer: back to the normal rate and burst
	f.paces[host].slowedAt = time.Now().Add(-2 * time.Hour)
	if l := f.limiter(host); float64(l.Limit()) != 100 || l.Burst() != 10 {
		t.Errorf("after BusyRecover the rate should be 100 with burst 10, got %v and %d", l.Limit(), l.Burst())
	}

	// a Crawl-delay host recovers to its Crawl-delay rate, not HostRatePerSecond
	slow := "delay.example"
	f.slowDown(slow, 2*time.Second)
	f.halveRate(slow)
	f.paces[slow].slowedAt = time.Now().Add(-2 * time.Hour)
	if l := f.limiter(slow); float64(l.Limit()) != 0.5 || l.Burst() != 1 {
		t.Errorf("a Crawl-delay 2s host should recover to 0.5/s with burst 1, got %v and %d", l.Limit(), l.Burst())
	}
}

func TestDecodeJSONSkipsAByteOrderMark(t *testing.T) {
	var out map[string]int
	if err := decodeJSON("https://x.example/api", []byte("\xef\xbb\xbf{\"jobs\": 3}"), &out); err != nil || out["jobs"] != 3 {
		t.Errorf("err = %v, out = %v; want jobs 3", err, out)
	}

	if err := decodeJSON("https://x.example/api", []byte("\xef\xbb\xbf  <!DOCTYPE html><html></html>"), &out); !errors.Is(err, ErrNotFound) {
		t.Errorf("a web page instead of data: err = %v, want ErrNotFound", err)
	}

	if err := decodeJSON("https://x.example/api", []byte("{oops"), &out); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("broken JSON: err = %v, want a decoding error", err)
	}
}

func TestHasTimeForDetails(t *testing.T) {
	f := NewFetcher(FetcherConfig{DetailReserve: time.Minute})

	if !f.HasTimeForDetails(context.Background()) {
		t.Error("no deadline: there is time")
	}

	short, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if f.HasTimeForDetails(short) {
		t.Error("30s left with a 1m reserve: no time")
	}

	long, cancelLong := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelLong()
	if !f.HasTimeForDetails(long) {
		t.Error("5m left with a 1m reserve: there is time")
	}
}

func TestTextHelpers(t *testing.T) {
	jd := HTMLToText("&lt;p&gt;We need&amp;nbsp;Go.&lt;/p&gt;&lt;ul&gt;&lt;li&gt;3-5 years of backend experience&lt;/li&gt;&lt;/ul&gt;")
	if !strings.Contains(jd, "We need Go.") || !strings.Contains(jd, "• 3-5 years") {
		t.Errorf("HTMLToText = %q", jd)
	}

	if got := findExperience(jd); got != "3-5 years" {
		t.Errorf("findExperience = %q", got)
	}

	if got := findExperience("Minimum experience: 2+ years in Java"); got != "2+ years" {
		t.Errorf("findExperience(min) = %q", got)
	}

	if DedupKey("C1", "Software Engineer ", []string{"Bengaluru"}) != DedupKey("C1", "software  engineer", []string{"bengaluru"}) {
		t.Error("dedup key must ignore case and spacing")
	}

	if guessWorkMode("", "Remote - India") != "REMOTE" || guessWorkMode("", "Bengaluru (Hybrid)") != "HYBRID" || guessWorkMode("onsite") != "ONSITE" {
		t.Error("guessWorkMode")
	}
}

func TestLooksLikeSignIn(t *testing.T) {
	for u, want := range map[string]bool{
		"https://accounts.google.com/v3/signin/identifier?continue=x": true,
		"https://login.microsoftonline.com/common/oauth2":             true,
		"https://acme.okta.com/app/x":                                 true,
		"https://careers.acme.com/login?next=/jobs":                   true,
		"https://careers.acme.com/sign-in":                            true,
		"https://jobs.acme.com/sso/start":                             true,
		"https://boards.greenhouse.io/acme":                           false,
		"https://careers.acme.com/jobs/logistics-engineer":            false,
		"https://careers.acme.com/blog/how-we-sign-interns":           false,
	} {
		if got := LooksLikeSignIn(u); got != want {
			t.Errorf("LooksLikeSignIn(%q) = %t, want %t", u, got, want)
		}
	}
}

func TestBusySiteIsAskedAgainAfterRetryAfter(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		calls++
		if calls <= 2 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"ok": true}`))
	}))
	defer srv.Close()

	f := NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 1 << 20,
		RespectRobots: true, BusyRetries: 2, BusyWait: time.Minute, BusyMaxWait: time.Minute, BusyRecover: time.Hour,
	})

	var out map[string]bool
	if err := f.GetJSON(context.Background(), srv.URL+"/jobs", &out); err != nil || !out["ok"] || calls != 3 {
		t.Fatalf("err = %v, out = %v, calls = %d; want success on the third call", err, out, calls)
	}

	host := strings.TrimPrefix(srv.URL, "http://")
	if got := f.limiter(host).Limit(); float64(got) > 25 {
		t.Errorf("two busy answers should halve the rate twice, got %v", got)
	}

	// out of retries: the busy answer is the error
	calls = -10
	if err := f.GetJSON(context.Background(), srv.URL+"/jobs", &out); err == nil || !strings.Contains(err.Error(), "status 429") {
		t.Errorf("err = %v, want status 429", err)
	}

	if got := f.busyWait(""); got != time.Minute {
		t.Errorf("no Retry-After waits BusyWait, got %v", got)
	}
	if got := f.busyWait("3600"); got != time.Minute {
		t.Errorf("Retry-After is capped at BusyMaxWait, got %v", got)
	}
}

func TestWorkdaySitesShareOnePace(t *testing.T) {
	f := NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 5, HostBurst: 2, MaxBodyBytes: 1 << 20,
		SharedPaceDomains: []string{"myworkdayjobs.com"}, SharedRatePerSecond: 1,
	})

	paypal := f.paceKey("paypal.wd1.myworkdayjobs.com")
	barclays := f.paceKey("BARCLAYS.wd3.myworkdayjobs.com:443")
	if paypal != "myworkdayjobs.com" || barclays != paypal {
		t.Fatalf("keys = %q %q, want both myworkdayjobs.com", paypal, barclays)
	}
	if f.limiter(paypal) != f.limiter(barclays) {
		t.Error("Workday sites must share one limiter")
	}
	if l := f.limiter(paypal); l.Limit() != 1 || l.Burst() != 1 {
		t.Errorf("shared pace = %v/s burst %d, want 1/s burst 1", l.Limit(), l.Burst())
	}

	other := f.paceKey("boards-api.greenhouse.io")
	if other != "boards-api.greenhouse.io" || f.limiter(other).Limit() != 5 {
		t.Errorf("other sites keep their own pace: %q %v", other, f.limiter(other).Limit())
	}
	if f.paceKey("notmyworkdayjobs.com") == "myworkdayjobs.com" {
		t.Error("only real subdomains share the pace")
	}
}

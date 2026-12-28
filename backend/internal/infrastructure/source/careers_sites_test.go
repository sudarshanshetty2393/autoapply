package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const postingPage = `<html><script type="application/ld+json">{"@type":"BreadcrumbList"}</script>
<script type="application/ld+json">{"@context":"http://schema.org","@type":"JobPosting","title":"%s","datePosted":"2026-12-28",
"jobLocation":[{"@type":"Place","address":{"addressLocality":"%s","addressRegion":"unavailable","addressCountry":"%s"}}],
"description":"&lt;p&gt;Build things.&lt;/p&gt;
&lt;p&gt;5+ years of Java experience&lt;/p&gt;"}</script></html>`

// serve answers with handler, and with open rules for robots.txt.
func serve(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\n"))
			return
		}
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	return srv.URL
}

func TestPhenomReadsEveryPageAndOnlyNewJobsInFull(t *testing.T) {
	pages, bodies := 0, []map[string]any{}
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/widgets" {
			pages++
			_, _ = fmt.Fprintf(w, postingPage, "Data Engineer", "Pune", "India")
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		if body["from"].(float64) == 0 {
			_, _ = w.Write([]byte(`{"refineSearch":{"totalHits":3,"data":{"jobs":[
				{"jobSeqNo":"A1","title":"Known","cityStateCountry":"Pune, Maharashtra, India","postedDate":"2026-11-30T00:00:00.000+0000",
				 "applyUrl":"https://acme.wd1.myworkdayjobs.com/Careers/job/Pune/Known_R-1/apply?source=x"},
				{"jobSeqNo":"B2","title":"Data Engineer","cityStateCountry":"Pune, Maharashtra, India","multi_location":["Pune","Chennai"]}]}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"refineSearch":{"totalHits":3,"data":{"jobs":[{"jobSeqNo":"C3","title":"Over the budget"}]}}}`))
	})

	p := NewPhenom(testFetcher(), 1, "India")
	p.baseURLFn = func(string) string { return url }
	records, err := p.FetchJobsKnowing(context.Background(), company("careers.acme.com/us/en"), map[string]bool{"A1": true})
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 2 || pages != 1 || len(bodies) != 2 || bodies[1]["from"].(float64) != 2 {
		t.Fatalf("got %d records, %d job pages, %d list pages", len(records), pages, len(bodies))
	}
	if got := fmt.Sprint(bodies[0]["selected_fields"]); got != "map[country:[India]]" {
		t.Errorf("country filter = %s", got)
	}
	if k := records[0]; !k.KeepStoredDetails || k.ApplyURL != "https://acme.wd1.myworkdayjobs.com/Careers/job/Pune/Known_R-1" || k.PostedAt == nil {
		t.Errorf("known job = %+v", k)
	}
	n := records[1]
	if !strings.Contains(n.JdText, "Build things.") || n.ExperienceText == "" || len(n.Locations) != 3 || n.ApplyURL != url+"/us/en/job/B2" {
		t.Errorf("new job = %+v", n)
	}
}

func TestPhenomWithoutAnAnswerIsNotAnEmptyList(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"status":"failure"}`)) })
	p := NewPhenom(testFetcher(), 5, "India")
	p.baseURLFn = func(string) string { return url }

	if _, err := p.FetchJobs(context.Background(), company("careers.acme.com/us/en")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound (every job would be closed)", err)
	}
	if _, err := p.FetchJobs(context.Background(), company("careers.acme.com")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bad token: err = %v", err)
	}
}

func TestCareersSiteFollowsOnlyTheCountrysLinks(t *testing.T) {
	asked := []string{}
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sitemap.xml" {
			_, _ = w.Write([]byte("\xef\xbb\xbf" + `<?xml version="1.0" encoding="utf-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
				<url><loc>https://jobs.acme.com/category/pune-jobs/1</loc></url>
				<url><loc>https://jobs.acme.com/job/pune/known/287/1</loc></url>
				<url><loc>https://jobs.acme.com/job/new-york/trader/287/2</loc></url>
				<url><loc>https://jobs.acme.com/jobs/w3/4/executive-indianapolis,-in</loc></url>
				<url><loc>https://jobs.acme.com/jobs/w3/4/engineer-acme-india</loc></url>
				<url><loc>https://jobs.acme.com/job/london/head-of-india-sales/287/3</loc></url>
				<url><loc>https://jobs.acme.com/job/chennai/gone/287/4</loc></url></urlset>`))
			return
		}
		asked = append(asked, r.URL.Path)
		switch {
		case strings.Contains(r.URL.Path, "gone"):
			w.WriteHeader(http.StatusNotFound)
		case strings.Contains(r.URL.Path, "london"):
			_, _ = fmt.Fprintf(w, postingPage, "Head of India Sales", "London", "GB")
		default:
			_, _ = fmt.Fprintf(w, postingPage, "Engineer &amp; Lead", "Bengaluru", "IN")
		}
	})

	c := NewCareersSite(testFetcher(), 10, "India")
	c.baseURLFn = func(string) string { return url }
	records, err := c.FetchJobsKnowing(context.Background(), company("jobs.acme.com/sitemap.xml"), map[string]bool{"/job/pune/known/287/1": true})
	if err != nil {
		t.Fatal(err)
	}

	if len(asked) != 3 || len(records) != 2 {
		t.Fatalf("asked %v, got %+v", asked, records)
	}
	if !records[0].KeepStoredDetails {
		t.Errorf("known job was read again: %+v", records[0])
	}
	if r := records[1]; r.Title != "Engineer & Lead" || r.Locations[0] != "Bengaluru, India" || r.PostedAt == nil || r.KeepStoredDetails {
		t.Errorf("new job = %+v", r)
	}
}

func TestCareersSiteThatChangedFails(t *testing.T) {
	list := `<urlset><url><loc>https://jobs.acme.com/about</loc></url></urlset>`
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sitemap.xml" {
			_, _ = w.Write([]byte(list))
			return
		}
		_, _ = w.Write([]byte("<html>No data here</html>"))
	})
	c := NewCareersSite(testFetcher(), 10, "India")
	c.baseURLFn = func(string) string { return url }

	if _, err := c.FetchJobs(context.Background(), company("jobs.acme.com/sitemap.xml")); !errors.Is(err, ErrNotFound) {
		t.Errorf("no jobs listed: err = %v", err)
	}
	list = `<urlset><url><loc>https://jobs.acme.com/job/pune/engineer/1/2</loc></url></urlset>`
	if _, err := c.FetchJobs(context.Background(), company("jobs.acme.com/sitemap.xml")); !errors.Is(err, errNoPosting) {
		t.Errorf("pages without data: err = %v", err)
	}
}

func TestJobFeed(t *testing.T) {
	job := func(id, city, country string) string {
		return `<job><title><![CDATA[ Engineer ]]></title><date><![CDATA[Mon, 28 Dec 2026 08:00:00 GMT]]></date><requisitionid>` + id +
			`</requisitionid><url>https://jobs.acme.com/in/jobs/` + id + `/</url><city>` + city + `</city><country>` + country +
			`</country><description><![CDATA[<p>Hello</p><p>3+ years of Go experience</p>]]></description></job>`
	}
	url := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?><source>` + job("1", "Bangalore", "IN") + job("1", "Chennai", "India") +
			job("2", "Peoria", "United States of America") + `</source>`))
	})
	f := NewJobFeed(testFetcher(), "India")
	f.baseURLFn = func(string) string { return url + "/feed" }

	records, err := f.FetchJobs(context.Background(), company("jobs.acme.com/feed"))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want the Indian job once", len(records))
	}
	r := records[0]
	if r.Title != "Engineer" || len(r.Locations) != 2 || r.PostedAt == nil || r.ExperienceText == "" || !strings.Contains(r.JdText, "Hello") {
		t.Errorf("job = %+v", r)
	}
}

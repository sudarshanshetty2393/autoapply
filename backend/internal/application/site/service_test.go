package site

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

var now = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

func settings() Settings {
	return Settings{
		BaseURL: "https://example.test", Refresh: time.Hour, SeenDays: 14, JobsShown: 3, MinJobs: 2, MinComboJobs: 3, MinCompanyJobs: 2,
		TopSkills: 5, SupportEmail: "help@example.test",
	}
}

func opening(company, title string, days int, cities ...string) repository.PublicJob {
	return repository.PublicJob{
		Title: title, CompanyId: "id-" + company, Company: company, Kinds: []string{"BACKEND"}, Cities: cities, Skills: []string{"Kafka", "Agile"},
		PostedAt: now.AddDate(0, 0, -days), SeenAt: now.AddDate(0, 0, -days),
	}
}

func TestPagesCountAndMixCompanies(t *testing.T) {
	jobs := []repository.PublicJob{
		opening("Acme", "Backend Engineer", 0, "pune"), opening("Acme", "Backend Engineer", 1, "bengaluru"), // one line, two jobs
		opening("Acme", "Go Engineer", 2, "pune"), opening("Acme", "Java Engineer", 3, "pune"), opening("Bolt", "Kafka Engineer", 9, "pune", "berlin"),
	}
	b := build(jobs, settings(), now)
	p := b.pages["kafka-jobs-in-pune"]
	if p == nil || p.total != 4 || p.week != 3 || len(p.companies) != 2 {
		t.Fatalf("kafka in pune: %+v", p)
	}
	var titles []string
	for _, j := range p.jobs {
		titles = append(titles, j.Title)
	}
	if got := strings.Join(titles, ", "); got != "Backend Engineer, Go Engineer, Kafka Engineer" {
		t.Errorf("two of a company, then the others: %s", got)
	}
	for _, slug := range []string{"", "jobs-in-pune", "jobs-in-bengaluru", "backend-developer-jobs", "kafka-jobs", "jobs-at-acme", "jobs-at-bolt"} {
		if b.pages[slug] == nil {
			t.Errorf("no page %q", slug)
		}
	}
	for _, slug := range []string{"agile-jobs", "jobs-in-berlin", "kafka-jobs-in-bengaluru"} { // too general, abroad, thin
		if b.pages[slug] != nil {
			t.Errorf("a page %q", slug)
		}
	}
}

func TestEveryKindOfWorkHasItsOwnPage(t *testing.T) {
	seen := map[string]string{}
	for _, k := range jobcategoryenum.Selectable {
		if workNames[string(k)] == "" {
			t.Errorf("%s has no name", k)
		}
	}
	for key, name := range workNames {
		seen[slugFor(topic{kind: work, name: name}, "")] = key
	}
	for name := range searchable() {
		slug := slugFor(topic{kind: skill, name: name}, "")
		if slug == "-jobs" || seen[slug] != "" {
			t.Errorf("skill %s and %s share %s", name, seen[slug], slug)
		}
		seen[slug] = name
	}
	if len(seen) < len(workNames)+50 {
		t.Errorf("only %d pages", len(seen))
	}
}

func TestSlugsAndText(t *testing.T) {
	for name, want := range map[string]string{"C++": "c-plus-plus", "C#": "c-sharp", ".NET": "dotnet", "D. E. Shaw & Co.": "d-e-shaw-and-co"} {
		if got := slugOf(name); got != want {
			t.Errorf("%s → %s", name, got)
		}
	}
	for n, want := range map[int]string{7: "7", 999: "999", 1000: "1,000", 12910: "12,910", 100000: "1,00,000", 12345678: "1,23,45,678"} {
		if got := number(n); got != want {
			t.Errorf("%d → %s, want %s", n, got, want)
		}
	}
	zero, two := 0, 2
	fresher := repository.PublicJob{Level: "JUNIOR"}
	senior := repository.PublicJob{Level: "SENIOR", ExpMin: &zero}
	asksTwo := repository.PublicJob{Level: "JUNIOR", ExpMin: &two}
	if !isFresher(&fresher) || isFresher(&senior) || isFresher(&asksTwo) {
		t.Error("freshers")
	}
}

func seed(t *testing.T) (SiteService, *siteService) {
	t.Helper()
	tx := testutil.TxDB(t)
	tx.Exec("UPDATE jobs SET in_india = false")
	c := entity.Company{Name: "Acme <Labs>", Slug: "acme-" + entity.NewID(), CareersURL: "https://acme.example", ATS: atsenum.LEVER, IsActive: true}
	if err := tx.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	add := func(title string, status jobstatusenum.JobStatus, seen time.Time) {
		id := entity.NewID()
		j := entity.Job{
			CompanyId: c.ID, Source: atsenum.LEVER, ATS: atsenum.LEVER, ExternalId: id, Title: title, JdHash: strings.Repeat("a", 64),
			DedupHash: strings.Repeat("b", 64), ApplyURL: "https://acme.example/" + id, Status: status, FirstSeenAt: seen, LastSeenAt: seen,
			JobFacts: entity.JobFacts{Kinds: []string{"BACKEND"}, InIndia: true, Cities: []string{"bengaluru"}, Skills: []string{"Kafka"}, FactsRead: true},
		}
		if err := tx.Create(&j).Error; err != nil {
			t.Fatal(err)
		}
	}
	add("Backend <b>Engineer</b>", jobstatusenum.OPEN, now)
	add("Platform Engineer", jobstatusenum.OPEN, now)
	add("Closed Engineer", jobstatusenum.CLOSED, now)
	add("Forgotten Engineer", jobstatusenum.OPEN, now.AddDate(0, 0, -30))
	s := NewSiteService(repository.NewRepository(tx), settings()).(*siteService)
	s.now = func() time.Time { return now }
	return s, s
}

func TestPageAndSitemap(t *testing.T) {
	svc, s := seed(t)
	ctx := t.Context()
	html, found, err := svc.Page(ctx, "jobs-in-bengaluru")
	if err != nil || !found {
		t.Fatalf("found %t: %v", found, err)
	}
	page := string(html)
	for _, want := range []string{
		"<title>Jobs in Bengaluru (Bangalore) | JobStride</title>", `<link rel="canonical" href="https://example.test/job-openings/jobs-in-bengaluru">`,
		"2 open jobs in Bengaluru", "Backend &lt;b&gt;Engineer&lt;/b&gt;", "Acme &lt;Labs&gt;", "BreadcrumbList", "open by invite", "help@example.test",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q", want)
		}
	}
	for _, not := range []string{"noindex", "Closed Engineer", "Forgotten Engineer", "Start free", "acme.example"} {
		if strings.Contains(page, not) {
			t.Errorf("has %q", not)
		}
	}

	html, found, err = svc.Page(ctx, "no-such-page")
	if err != nil || found || !strings.Contains(string(html), "noindex") || !strings.Contains(string(html), "/job-openings/jobs-in-bengaluru") {
		t.Errorf("a missing page: found %t, %v", found, err)
	}

	raw, err := svc.Sitemap(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var set urlSet
	if xmlErr := xml.Unmarshal(raw, &set); xmlErr != nil {
		t.Fatal(xmlErr)
	}
	locs := map[string]string{}
	for _, u := range set.URLs {
		locs[u.Loc] = u.LastMod
	}
	if locs["https://example.test/job-openings/jobs-in-bengaluru"] != "2026-12-29" || locs["https://example.test/"] != "" ||
		len(locs) != len(publicPages)+5 { // all, the city, the kind, the skill, the company; combinations are too thin
		t.Errorf("%v", locs)
	}

	s.st.SignupOpen = true
	html, _, _ = svc.Page(ctx, "")
	if !strings.Contains(string(html), "Start free with Google") || strings.Contains(string(html), "open by invite") {
		t.Error("open sign-up isn't said")
	}
}

func TestAPageWithFewJobsIsKeptOutOfSearchEngines(t *testing.T) {
	svc, s := seed(t)
	s.st.MinCompanyJobs = 3
	html, found, err := svc.Page(t.Context(), "jobs-at-acme-labs")
	if err != nil || !found || !strings.Contains(string(html), "noindex, follow") {
		t.Errorf("found %t, %v", found, err)
	}
	raw, _ := svc.Sitemap(t.Context())
	if strings.Contains(string(raw), "jobs-at-acme-labs") {
		t.Error("it is in the sitemap")
	}
}

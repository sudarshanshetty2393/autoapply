package site

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// topicKind is what a page's jobs have in common.
type topicKind int

const (
	everything topicKind = iota
	work
	skill
	people // freshers, remote
	company
)

// topic is one side of a page: a kind of work, a skill, a company …; with a city it is another page.
type topic struct {
	kind topicKind
	key  string
	name string
}

// job is a line in a page's list.
type job struct {
	Title, Company, Where, Years, Mode string
	Posted                             time.Time
}

// page counts the jobs that belong to it.
type page struct {
	topic
	city   string // key, "" for all of India
	slug   string
	total  int
	week   int       // posted in the last seven days
	newest time.Time // when its newest job came in

	jobs, more          []job // more: only shown when jobs has room left
	perCompany          map[string]int
	seen                map[string]bool
	companies, cities   map[string]int
	skills, experiences map[string]int
}

// snapshot is every page, worked out at one time.
type snapshot struct {
	at        time.Time
	pages     map[string]*page
	companies map[string]string // id → name
}

const (
	week = 7 * 24 * time.Hour
	// a page's list shows this many jobs of one company before others get their turn
	perCompanyShown = 2
	junior          = 1
	early           = 3
	mid             = 6
	allSlug         = ""
)

// the steps of experience asked for, in order
const (
	expFresher = "0–1 years"
	expJunior  = "1–3 years"
	expMid     = "3–6 years"
	expSenior  = "6+ years"
)

var (
	experienceOrder = []string{expFresher, expJunior, expMid, expSenior}
	notSlug         = regexp.MustCompile(`[^a-z0-9]+`)
	slugWords       = strings.NewReplacer(
		"c++", "c-plus-plus", "c#", "c-sharp", ".net", "dotnet", "&", " and ", "+", " plus ", "’", "", "'", "",
	)
)

func slugOf(name string) string {
	return strings.Trim(notSlug.ReplaceAllString(slugWords.Replace(strings.ToLower(name)), "-"), "-")
}

// slugFor is a page's address: "kafka-jobs-in-pune", "jobs-in-pune", "jobs-at-razorpay".
func slugFor(t topic, city string) string {
	if t.kind == company {
		return "jobs-at-" + slugOf(t.name)
	}
	s := "jobs"
	if t.kind != everything {
		s = slugOf(t.name) + "-jobs"
	}
	if city != "" {
		s += "-in-" + city
	}
	if s == "jobs" {
		return allSlug
	}

	return s
}

// searchable are the skills with a page of their own.
func searchable() map[string]bool {
	out := maps.Clone(skillExtras)
	for _, s := range skills.Default().Skills() {
		if skillGroups[s.Category] && !skillsLeftOut[s.Name] {
			out[s.Name] = true
		}
	}

	return out
}

// builder turns jobs into pages.
type builder struct {
	st        Settings
	now       time.Time
	pages     map[string]*page
	companies map[string]string
	skills    map[string]bool
	indian    map[string]bool
}

func build(jobs []repository.PublicJob, st Settings, now time.Time) *snapshot {
	b := &builder{st: st, now: now, pages: map[string]*page{}, companies: map[string]string{}, skills: searchable(), indian: map[string]bool{}}
	for _, c := range place.IndiaCities() {
		b.indian[c.Key] = true
	}
	b.page(topic{}, "")
	for i := range jobs {
		b.add(&jobs[i])
	}
	for slug, p := range b.pages {
		if room := st.JobsShown - len(p.jobs); room > 0 {
			p.jobs = append(p.jobs, p.more[:min(room, len(p.more))]...)
			slices.SortStableFunc(p.jobs, func(a, b job) int { return b.Posted.Compare(a.Posted) })
		}
		p.more, p.seen, p.perCompany = nil, nil, nil // only needed while counting
		if p.kind != everything && p.city != "" && p.total < st.MinComboJobs {
			delete(b.pages, slug) // thin, and there are many
		}
	}

	return &snapshot{at: now, pages: b.pages, companies: b.companies}
}

func (b *builder) add(j *repository.PublicJob) {
	b.companies[j.CompanyId] = j.Company
	cities := slices.DeleteFunc(slices.Clone([]string(j.Cities)), func(c string) bool { return !b.indian[c] })
	line := job{
		Title: strings.TrimSpace(j.Title), Company: j.Company, Where: whereText(cities), Years: yearsText(j.ExpMin, j.ExpMax),
		Mode: modeText(j.WorkMode), Posted: j.PostedAt,
	}
	for _, t := range b.topics(j) {
		b.count(b.page(t, ""), j, cities, line)
		if t.kind == company {
			continue
		}
		for _, c := range cities {
			b.count(b.page(t, c), j, cities, line)
		}
	}
}

// topics are the pages a job belongs to, leaving cities aside.
func (b *builder) topics(j *repository.PublicJob) []topic {
	out := []topic{{}, {kind: company, key: j.CompanyId, name: j.Company}}
	if j.Software {
		out = append(out, topic{kind: work, key: engineer, name: workNames[engineer]})
	}
	for _, k := range j.Kinds {
		if name := workNames[k]; name != "" {
			out = append(out, topic{kind: work, key: k, name: name})
		}
	}
	for _, s := range j.Skills {
		if b.skills[s] {
			out = append(out, topic{kind: skill, key: s, name: s})
		}
	}
	if isFresher(j) {
		out = append(out, topic{kind: people, key: freshers, name: "Fresher"})
	}
	if j.WorkMode == remote {
		out = append(out, topic{kind: people, key: remote, name: "Remote"})
	}

	return out
}

func isFresher(j *repository.PublicJob) bool {
	switch jobtitle.Level(j.Level) {
	case jobtitle.INTERN, jobtitle.JUNIOR:
		return j.ExpMin == nil || *j.ExpMin <= junior
	case jobtitle.UNKNOWN, "":
		return j.ExpMin != nil && *j.ExpMin == 0
	default:
		return false
	}
}

func (b *builder) page(t topic, city string) *page {
	slug := slugFor(t, city)
	p := b.pages[slug]
	if p == nil {
		p = &page{
			topic: t, city: city, slug: slug, perCompany: map[string]int{}, seen: map[string]bool{}, companies: map[string]int{},
			cities: map[string]int{}, skills: map[string]int{}, experiences: map[string]int{},
		}
		b.pages[slug] = p
	}

	return p
}

func (b *builder) count(p *page, j *repository.PublicJob, cities []string, line job) {
	p.total++
	if b.now.Sub(j.PostedAt) < week {
		p.week++
	}
	if j.SeenAt.After(p.newest) {
		p.newest = j.SeenAt
	}
	p.companies[j.CompanyId]++
	for _, c := range cities {
		p.cities[c]++
	}
	for _, s := range j.Skills {
		p.skills[s]++
	}
	if e := experience(j.ExpMin); e != "" {
		p.experiences[e]++
	}

	// the same opening in ten cities is one line
	same := j.CompanyId + "\n" + strings.ToLower(line.Title)
	if p.seen[same] || len(p.jobs) >= b.st.JobsShown {
		return
	}
	p.seen[same] = true
	if p.kind != company && p.perCompany[j.CompanyId] >= perCompanyShown {
		if len(p.more) < b.st.JobsShown {
			p.more = append(p.more, line)
		}
		return
	}
	p.perCompany[j.CompanyId]++
	p.jobs = append(p.jobs, line)
}

func experience(from *int) string {
	switch {
	case from == nil:
		return ""
	case *from < junior:
		return expFresher
	case *from < early:
		return expJunior
	case *from < mid:
		return expMid
	}

	return expSenior
}

// listed: the page has enough jobs to be worth finding. Others still open, but search engines are told to leave them.
func (st Settings) listed(p *page) bool {
	switch {
	case p.kind == everything && p.city == "":
		return true
	case p.kind == company:
		return p.total >= st.MinCompanyJobs
	case p.kind != everything && p.city != "":
		return p.total >= st.MinComboJobs
	}

	return p.total >= st.MinJobs
}

// ranked are the keys of a count, highest first.
func ranked(counts map[string]int) []string {
	return slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
}

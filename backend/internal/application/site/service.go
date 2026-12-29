// Package site is what search engines and people without an account see of the job board: pages of openings by kind of
// work, skill, city and company, and the sitemap. They are plain HTML made here, not by the web app.
package site

import (
	"bytes"
	"context"
	"embed"
	"encoding/xml"
	"fmt"
	"html/template"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/handlers"
)

type SiteService interface {
	// Page is a page of openings; found is false for one that doesn't exist (the HTML then says so)
	Page(ctx context.Context, slug string) (html []byte, found bool, err httperror.AppError)
	Sitemap(ctx context.Context) ([]byte, httperror.AppError)
}

type siteService struct {
	repo repository.Repository
	st   Settings
	now  func() time.Time

	mu         sync.Mutex
	current    *snapshot
	refreshing bool
}

func NewSiteService(repo repository.Repository, st Settings) SiteService {
	return &siteService{repo: repo, st: st, now: time.Now}
}

const (
	linksShown    = 12
	hubLinksShown = 40
	skillsShown   = 8
	namesInText   = 3
	refreshLimit  = time.Minute
	allPercent    = 100
	dateFormat    = "2006-01-02"
	dayFormat     = "2 January 2006"
)

//go:embed templates/page.html
var files embed.FS

var pageTemplate = template.Must(template.ParseFS(files, "templates/page.html"))

// publicPages are the web app's own pages that anyone can read.
var publicPages = []string{"/", "/about", "/contact", "/terms", "/privacy", "/refunds"}

// board is the current snapshot. The first visitor waits for it; later ones get the old one while a new one is made.
func (s *siteService) board(ctx context.Context) (*snapshot, httperror.AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		snap, err := s.read(ctx)
		if err != nil {
			return nil, err
		}
		s.current = snap
	}
	if !s.refreshing && s.now().Sub(s.current.at) > s.st.Refresh {
		s.refreshing = true
		go s.refresh(context.WithoutCancel(ctx))
	}

	return s.current, nil
}

func (s *siteService) refresh(ctx context.Context) {
	defer handlers.PanicHandler()
	ctx, cancel := context.WithTimeout(ctx, refreshLimit)
	defer cancel()
	snap, err := s.read(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshing = false
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "refreshing the public job pages failed, the old ones stay: %v", err)
		s.current.at = s.now() // try again after the usual wait, not at every visit
		return
	}
	s.current = snap
}

func (s *siteService) read(ctx context.Context) (*snapshot, httperror.AppError) {
	now := s.now()
	jobs, err := s.repo.JobRepository.Public(ctx, now.AddDate(0, 0, -s.st.SeenDays), s.st.TopSkills, nil)
	if err != nil {
		return nil, err
	}

	return build(jobs, s.st, now), nil
}

func (s *siteService) Page(ctx context.Context, slug string) ([]byte, bool, httperror.AppError) {
	b, err := s.board(ctx)
	if err != nil {
		return nil, false, err
	}
	p := b.pages[slug]
	v := View{
		Title: "Page not found", Heading: "This page isn’t here", Missing: true, NoIndex: true,
		Intro:  "The jobs it listed may have closed. These pages have openings now.",
		Groups: s.hubGroups(b),
	}
	if p != nil {
		v = s.view(b, p)
	}
	v.BaseURL, v.SignupOpen, v.SupportEmail = s.st.BaseURL, s.st.SignupOpen, s.st.SupportEmail

	var out bytes.Buffer
	if tmplErr := pageTemplate.Execute(&out, v); tmplErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "drawing the public page %q failed: %v", slug, tmplErr)
		return nil, false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "drawing the page failed")
	}

	return out.Bytes(), p != nil, nil
}

func (s *siteService) Sitemap(ctx context.Context) ([]byte, httperror.AppError) {
	b, err := s.board(ctx)
	if err != nil {
		return nil, err
	}
	set := urlSet{}
	for _, path := range publicPages {
		set.URLs = append(set.URLs, siteURL{Loc: s.st.BaseURL + path})
	}
	slugs := make([]string, 0, len(b.pages))
	for slug, p := range b.pages {
		if s.st.listed(p) {
			slugs = append(slugs, slug)
		}
	}
	slices.Sort(slugs)
	for _, slug := range slugs {
		u := siteURL{Loc: s.st.BaseURL + href(slug)}
		if newest := b.pages[slug].newest; !newest.IsZero() {
			u.LastMod = newest.UTC().Format(dateFormat)
		}
		set.URLs = append(set.URLs, u)
	}
	out, xmlErr := xml.MarshalIndent(set, "", " ")
	if xmlErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "writing the sitemap failed: %v", xmlErr)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "writing the sitemap failed")
	}

	return append([]byte(xml.Header), out...), nil
}

func href(slug string) string {
	if slug == allSlug {
		return Path
	}

	return Path + "/" + slug
}

func (s *siteService) view(b *snapshot, p *page) View {
	hub := p.kind == everything && p.city == ""
	v := View{
		Title: p.title(), Heading: p.heading(), Canonical: s.st.BaseURL + href(p.slug), NoIndex: !s.st.listed(p),
		Total: p.total, Updated: b.at.Format(dayFormat), Crumbs: s.crumbs(p),
	}
	v.Intro = s.intro(b, p)
	v.Description = v.Intro
	if hub {
		v.Title = "Jobs in India from companies’ own careers pages"
	}
	v.Facts = []Fact{{number(p.total), "open jobs"}, {number(p.week), "posted this week"}}
	if p.kind != company {
		v.Facts = append(v.Facts, Fact{number(len(p.companies)), "companies hiring"})
	}
	if p.city == "" {
		v.Facts = append(v.Facts, Fact{number(len(p.cities)), "cities"})
	}
	for _, j := range p.jobs {
		meta := slices.DeleteFunc([]string{j.Where, j.Mode, j.Years}, func(t string) bool { return t == "" })
		v.Jobs = append(v.Jobs, JobLine{
			Title: j.Title, Company: j.Company, CompanyHref: s.companyHref(b, p, j.Company), Meta: strings.Join(meta, " · "),
			Posted: agoText(j.Posted, b.at),
		})
	}
	if rest := p.total - len(p.jobs); rest > 0 {
		v.Rest = number(rest)
	}
	v.Experience, v.Skills = s.shares(b, p)
	v.Groups = s.groups(b, p, hub)
	v.Data = breadcrumbs(s.st.BaseURL, v.Crumbs, v.Heading)

	return v
}

// companyHref leads to a company's page when it has one.
func (s *siteService) companyHref(b *snapshot, p *page, name string) string {
	if to := b.pages[slugFor(topic{kind: company, name: name}, "")]; to != nil && to != p && s.st.listed(to) {
		return href(to.slug)
	}

	return ""
}

func (s *siteService) crumbs(p *page) []Link {
	if p.slug == allSlug {
		return nil
	}
	out := []Link{{Name: "Jobs in India", Href: Path}}
	if p.kind != everything && p.city != "" {
		up := topic{kind: p.kind, name: p.name}
		out = append(out, Link{Name: p.name + " jobs", Href: href(slugFor(up, ""))})
	}

	return out
}

// intro says in two sentences what is on the page, from its own numbers.
func (s *siteService) intro(b *snapshot, p *page) string {
	if p.total == 0 {
		return "There are no open jobs here right now."
	}
	in := "in " + cityName(p.city)
	var first string
	switch p.kind {
	case company:
		first = fmt.Sprintf("%s has %s %s", p.name, counted(p.total, "open job", "open jobs"), in)
	case everything:
		first = fmt.Sprintf("%s %s, read from companies’ own careers pages", counted(p.total, "open job", "open jobs"), in)
	default:
		first = fmt.Sprintf("%s %s", counted(p.total, inSentence(p.topic)+" job", inSentence(p.topic)+" jobs"), in)
	}
	if p.week > 0 {
		first += fmt.Sprintf(", %s posted this week", number(p.week))
	}
	if p.kind == company {
		if top := s.names(p.cities, cityName); len(top) > 0 {
			return first + ". Most are in " + list(top) + "."
		}
		return first + "."
	}

	return first + ". Hiring most: " + list(s.names(p.companies, func(id string) string { return b.companies[id] })) + "."
}

func (s *siteService) names(counts map[string]int, name func(string) string) []string {
	keys := ranked(counts)
	out := make([]string, 0, namesInText)
	for _, k := range keys[:min(namesInText, len(keys))] {
		out = append(out, name(k))
	}

	return out
}

// inSentence is a topic's name in the middle of a sentence: "backend developer", but "Kafka" and "HR and recruiter".
func inSentence(t topic) string {
	first, _, _ := strings.Cut(t.name, " ")
	if t.kind == skill || strings.ToUpper(first) == first || first == "DevOps" {
		return t.name
	}

	return strings.ToLower(t.name[:1]) + t.name[1:]
}

func (s *siteService) shares(b *snapshot, p *page) (years []Share, asked []Share) {
	known := 0
	for _, n := range p.experiences {
		known += n
	}
	for _, name := range experienceOrder {
		if n := p.experiences[name]; n > 0 && known >= s.st.MinCompanyJobs {
			years = append(years, Share{Name: name, Percent: percent(n, known)})
		}
	}
	for _, name := range ranked(p.skills) {
		if len(asked) == skillsShown || p.total < s.st.MinCompanyJobs {
			break
		}
		if p.kind == skill && name == p.key {
			continue
		}
		share := Share{Name: name, Percent: percent(p.skills[name], p.total)}
		if to := b.pages[slugFor(topic{kind: skill, name: name}, "")]; to != nil && to.kind == skill && s.st.listed(to) {
			share.Href = href(to.slug)
		}
		asked = append(asked, share)
	}

	return years, asked
}

func percent(n int, of int) int {
	return max(1, int(math.Round(float64(n)*allPercent/float64(of))))
}

func (s *siteService) groups(b *snapshot, p *page, hub bool) []Group {
	switch {
	case hub:
		return s.hubGroups(b)
	case p.kind == company:
		return s.keep(
			s.links(b, "More companies hiring", linksShown, func(o *page) bool { return o.kind == company && o != p }),
			s.links(b, "Jobs by city", linksShown, func(o *page) bool { return o.kind == everything && o.city != "" }),
		)
	case p.kind == everything:
		return s.keep(
			s.links(b, "By kind of work in "+cityName(p.city), linksShown, func(o *page) bool { return o.city == p.city && o.kind == work }),
			s.links(b, "By skill in "+cityName(p.city), linksShown, func(o *page) bool { return o.city == p.city && o.kind == skill }),
			s.hiring(b, p),
			s.links(b, "Other cities", linksShown, func(o *page) bool { return o.kind == everything && o.city != "" && o != p }),
		)
	}

	return s.keep(
		s.links(b, p.name+" jobs by city", linksShown, func(o *page) bool { return o.topic == p.topic && o.city != "" && o != p }),
		s.hiring(b, p),
		s.links(b, "Related jobs in "+cityName(p.city), linksShown, func(o *page) bool {
			return o.city == p.city && o != p && (o.kind == p.kind || o.kind == people || p.kind == people && o.kind == work)
		}),
	)
}

func (s *siteService) hubGroups(b *snapshot) []Group {
	return s.keep(
		s.links(b, "Jobs by city", hubLinksShown, func(o *page) bool { return o.kind == everything && o.city != "" }),
		s.links(b, "Freshers and remote", linksShown, func(o *page) bool { return o.kind == people && o.city == "" }),
		s.links(b, "Jobs by kind of work", len(workNames), func(o *page) bool { return o.kind == work && o.city == "" }),
		s.links(b, "Jobs by skill", hubLinksShown, func(o *page) bool { return o.kind == skill && o.city == "" }),
		s.links(b, "Companies hiring", hubLinksShown, func(o *page) bool { return o.kind == company }),
	)
}

// hiring are the companies with the most jobs on this page.
func (s *siteService) hiring(b *snapshot, p *page) Group {
	g := Group{Title: "Companies hiring"}
	for _, id := range ranked(p.companies) {
		if len(g.Links) == linksShown {
			break
		}
		if to := s.companyHref(b, p, b.companies[id]); to != "" {
			g.Links = append(g.Links, Link{Name: b.companies[id], Href: to, Note: number(p.companies[id])})
		}
	}

	return g
}

func (s *siteService) keep(groups ...Group) []Group {
	return slices.DeleteFunc(groups, func(g Group) bool { return len(g.Links) == 0 })
}

// links are the biggest listed pages that match.
func (s *siteService) links(b *snapshot, title string, most int, match func(*page) bool) Group {
	counts := map[string]int{}
	for slug, p := range b.pages {
		if s.st.listed(p) && match(p) {
			counts[slug] = p.total
		}
	}
	g := Group{Title: title}
	for _, slug := range ranked(counts) {
		if len(g.Links) == most {
			break
		}
		p := b.pages[slug]
		name := p.name
		switch {
		case p.kind == everything, title == p.name+" jobs by city":
			name = cityName(p.city)
		case p.kind != company:
			name += " jobs"
		}
		g.Links = append(g.Links, Link{Name: name, Href: href(slug), Note: number(p.total)})
	}

	return g
}

// breadcrumbs tell search engines where a page belongs (schema.org).
func breadcrumbs(base string, crumbs []Link, heading string) any {
	if len(crumbs) == 0 {
		return nil
	}
	items := make([]map[string]any, 0, len(crumbs)+1)
	for i, c := range crumbs {
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "name": c.Name, "item": base + c.Href})
	}
	items = append(items, map[string]any{"@type": "ListItem", "position": len(items) + 1, "name": heading})

	return map[string]any{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": items}
}

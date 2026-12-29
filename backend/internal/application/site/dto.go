package site

import (
	"encoding/xml"
	"time"
)

// Settings come from SITE_* env settings (and the addresses the app already knows).
type Settings struct {
	BaseURL        string
	Refresh        time.Duration // pages are worked out again after this
	SeenDays       int           // jobs their board hasn't shown for this long are left out
	JobsShown      int
	MinJobs        int // a page with fewer jobs isn't offered to search engines
	MinComboJobs   int // … of a kind of work or a skill in one city
	MinCompanyJobs int
	TopSkills      int  // a job counts for the skills it mentions most
	SignupOpen     bool // anyone can sign in; off: by invite
	SupportEmail   string
}

// View is what the page template draws.
type View struct {
	Title, Description, Heading, Intro string
	Canonical, BaseURL                 string
	NoIndex, Missing                   bool
	Crumbs                             []Link
	Updated                            string
	Facts                              []Fact
	Jobs                               []JobLine
	Total                              int
	Rest                               string // "1,224 more"
	Experience                         []Share
	Skills                             []Share
	Groups                             []Group
	SignupOpen                         bool
	SupportEmail                       string
	Data                               any // structured data for search engines
}

type (
	// Link leads to another page; Note is the small text beside it.
	Link struct{ Name, Href, Note string }
	// Group is a titled set of links.
	Group struct {
		Title string
		Links []Link
	}
	// Fact is a number worth reading first.
	Fact struct{ Value, Label string }
	// Share is a part of the page's jobs, as a bar.
	Share struct {
		Name, Href string
		Percent    int
	}
	// JobLine is one opening.
	JobLine struct{ Title, Company, CompanyHref, Meta, Posted string }
)

// urlSet is a sitemap.
type urlSet struct {
	XMLName xml.Name  `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []siteURL `xml:"url"`
}

type siteURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// Package resumedoc is a resume as sections: what the ATS checker reads, what the builder rewrites and renders, and
// what tailoring adjusts for one job. Contact details are kept apart (Contact), filled from the profile when a
// resume is rendered, so they never go to an AI provider.
package resumedoc

import "strings"

// Doc is the body of a resume, in the order a recruiter reads it.
type Doc struct {
	Summary        string    `json:"summary"`
	Skills         []string  `json:"skills"`
	Experience     []Role    `json:"experience"`
	Projects       []Project `json:"projects"`
	Education      []School  `json:"education"`
	Certifications []string  `json:"certifications"`
	Achievements   []string  `json:"achievements"`
	// Headings are the section headings as the resume writes them ("Work Experience", "My Journey"), in order
	Headings []string `json:"headings"`
}

// Role is one job or internship.
type Role struct {
	Title    string   `json:"title"`
	Company  string   `json:"company"`
	Location string   `json:"location"`
	Start    string   `json:"start"`
	End      string   `json:"end"`
	Bullets  []string `json:"bullets"`
}

// Project is a personal, college or open-source project.
type Project struct {
	Name    string   `json:"name"`
	Tech    []string `json:"tech"`
	Date    string   `json:"date"`
	Bullets []string `json:"bullets"`
}

// School is one degree or course.
type School struct {
	Degree      string `json:"degree"`
	Institution string `json:"institution"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Grade       string `json:"grade"`
}

// Contact is the header of a rendered resume, from the user's profile.
type Contact struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	Location string   `json:"location"`
	Links    []string `json:"links"`
}

// Bullets returns every bullet of the resume (experience, then projects), for checks that look at each one.
func (d Doc) Bullets() []string {
	var out []string
	for _, r := range d.Experience {
		out = append(out, r.Bullets...)
	}
	for _, p := range d.Projects {
		out = append(out, p.Bullets...)
	}

	return out
}

// Text is the whole body as plain text, for comparing one version with another.
func (d Doc) Text() string {
	var b strings.Builder
	add := func(parts ...string) {
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				b.WriteString(p)
				b.WriteByte('\n')
			}
		}
	}
	add(d.Summary)
	add(d.Skills...)
	for _, r := range d.Experience {
		add(r.Title, r.Company, r.Location, r.Start, r.End)
		add(r.Bullets...)
	}
	for _, p := range d.Projects {
		add(p.Name, p.Date)
		add(p.Tech...)
		add(p.Bullets...)
	}
	for _, s := range d.Education {
		add(s.Degree, s.Institution, s.Start, s.End, s.Grade)
	}
	add(d.Certifications...)
	add(d.Achievements...)

	return b.String()
}

// Empty reports whether the reading found nothing to work with.
func (d Doc) Empty() bool {
	return len(d.Experience) == 0 && len(d.Projects) == 0 && len(d.Education) == 0 && len(d.Skills) == 0
}

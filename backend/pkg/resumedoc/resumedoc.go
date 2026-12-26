// Package resumedoc is a resume as sections: what the ATS checker reads, what the builder rewrites and renders, and
// what tailoring adjusts for one job. Contact details are kept apart (Contact), filled from the profile when a
// resume is rendered, so they never go to an AI provider.
package resumedoc

import (
	"slices"
	"strconv"
	"strings"
)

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
	// Sections is the order a built resume shows its sections in (section keys); empty means DefaultSections
	Sections []string `json:"sections,omitempty"`

	// Only resumes written in the resume writer have these. SkillGroups shows skills under labels (Skills still has
	// them all), Titles are the user's own section headings by section key, and Extra are sections of their own
	// (key ExtraKey(i) in Sections). Their text may have **bold** parts.
	SkillGroups []SkillGroup      `json:"skillGroups,omitempty"`
	Titles      map[string]string `json:"titles,omitempty"`
	Extra       []Extra           `json:"extra,omitempty"`
}

// SkillGroup is one labelled line of skills ("Languages: Go, Java").
type SkillGroup struct {
	Label  string   `json:"label"`
	Skills []string `json:"skills"`
}

// Extra is a section the usual ones don't cover ("Publications"): lines of text, then bullets.
type Extra struct {
	Title string   `json:"title"`
	Text  []string `json:"text"`
	Items []string `json:"items"`
}

const extraPrefix = "extra:"

// ExtraKey is the section key of the i-th extra section.
func ExtraKey(i int) string {
	return extraPrefix + strconv.Itoa(i)
}

// ExtraOf is the extra section a key names, or nil.
func (d Doc) ExtraOf(key string) *Extra {
	n, ok := strings.CutPrefix(key, extraPrefix)
	i, err := strconv.Atoi(n)
	if !ok || err != nil || i < 0 || i >= len(d.Extra) || key != ExtraKey(i) { // "extra:00" isn't a second key
		return nil
	}

	return &d.Extra[i]
}

// Section keys, for Doc.Sections.
const (
	SectionSummary        = "summary"
	SectionExperience     = "experience"
	SectionProjects       = "projects"
	SectionEducation      = "education"
	SectionSkills         = "skills"
	SectionCertifications = "certifications"
	SectionAchievements   = "achievements"
)

// AllSections are every section key, in the order an experienced candidate's resume usually shows them.
var AllSections = []string{
	SectionSummary, SectionExperience, SectionProjects, SectionSkills, SectionEducation, SectionCertifications, SectionAchievements,
}

// freshersSections lead with education and projects, which carry a resume with little work experience.
var freshersSections = []string{
	SectionSummary, SectionEducation, SectionProjects, SectionSkills, SectionExperience, SectionCertifications, SectionAchievements,
}

// Order is the section order to show: the doc's own (unknown keys dropped, missing ones added at the end), or the
// usual order for the experience: freshers (no job beyond internships, or under a year) lead with education.
func (d Doc) Order(experienceYears *float64) []string {
	usual := AllSections
	if len(d.Sections) == 0 && (len(d.Experience) == 0 || (experienceYears != nil && *experienceYears < 1)) {
		usual = freshersSections
	}
	if len(d.Sections) == 0 && len(d.Extra) == 0 {
		return usual
	}

	all := append(append([]string{}, d.Sections...), usual...)
	for i := range d.Extra {
		all = append(all, ExtraKey(i))
	}
	out, seen := []string{}, map[string]bool{}
	for _, s := range all {
		if !seen[s] && (slices.Contains(AllSections, s) || d.ExtraOf(s) != nil) {
			seen[s] = true
			out = append(out, s)
		}
	}

	return out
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
	for _, e := range d.Extra {
		add(e.Title)
		add(e.Text...)
		add(e.Items...)
	}

	return b.String()
}

// Empty reports whether the reading found nothing to work with.
func (d Doc) Empty() bool {
	return len(d.Experience) == 0 && len(d.Projects) == 0 && len(d.Education) == 0 && len(d.Skills) == 0
}

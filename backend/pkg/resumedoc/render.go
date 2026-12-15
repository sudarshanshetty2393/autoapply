package resumedoc

import (
	"bytes"
	"embed"
	"html/template"
	"strings"
)

// Templates a resume can be built with: both one column, real text and standard fonts.
const (
	Classic = "CLASSIC" // serif headings, centred name
	Modern  = "MODERN"  // sans throughout, ink headings
)

// Templates lists the template keys.
var Templates = []string{Classic, Modern}

//go:embed templates/resume.html
var templateFS embed.FS

var page = template.Must(template.New("resume.html").Funcs(template.FuncMap{
	"join": strings.Join,
	"dates": func(start, end string) string {
		switch {
		case start != "" && end != "":
			return start + " – " + end
		default:
			return start + end
		}
	},
}).ParseFS(templateFS, "templates/resume.html"))

// HTML renders the resume as a printable A4 page. sections is the order to show them in (Doc.Order).
func HTML(doc Doc, contact Contact, tmpl string, sections []string) ([]byte, error) {
	if tmpl != Classic {
		tmpl = Modern
	}
	var b bytes.Buffer
	err := page.Execute(&b, struct {
		Doc      Doc
		Contact  Contact
		Template string
		Sections []string
	}{doc, contact, tmpl, sections})

	return b.Bytes(), err
}

var headingOf = map[string]string{
	SectionSummary: "Summary", SectionExperience: "Experience", SectionProjects: "Projects", SectionEducation: "Education",
	SectionSkills: "Skills", SectionCertifications: "Certifications", SectionAchievements: "Achievements",
}

// PrintedHeadings are the headings the templates print, for the sections that have something in them.
func (d Doc) PrintedHeadings(sections []string) []string {
	filled := map[string]bool{
		SectionSummary: d.Summary != "", SectionExperience: len(d.Experience) > 0, SectionProjects: len(d.Projects) > 0,
		SectionEducation: len(d.Education) > 0, SectionSkills: len(d.Skills) > 0,
		SectionCertifications: len(d.Certifications) > 0, SectionAchievements: len(d.Achievements) > 0,
	}
	out := []string{}
	for _, s := range sections {
		if filled[s] {
			out = append(out, headingOf[s])
		}
	}

	return out
}

// PlainText is the resume as an ATS reads the rendered page: contact line, then each section with its heading.
// The ATS check scores it before the PDF exists (while the user edits).
func PlainText(doc Doc, contact Contact, sections []string) string {
	var b strings.Builder
	line := func(parts ...string) {
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				b.WriteString(p)
				b.WriteByte('\n')
			}
		}
	}
	line(contact.Name, strings.Join(append([]string{contact.Email, contact.Phone, contact.Location}, contact.Links...), " · "))
	for _, s := range sections {
		if body := sectionLines(doc, s); len(body) > 0 {
			line(headingOf[s])
			line(body...)
		}
	}

	return b.String()
}

// sectionLines is one section's text, line by line (nothing when it's empty).
func sectionLines(doc Doc, section string) []string {
	out := []string{}
	switch section {
	case SectionSummary:
		out = append(out, doc.Summary)
	case SectionExperience:
		for _, r := range doc.Experience {
			out = append(append(out, r.Title+", "+r.Company, r.Start+" – "+r.End), r.Bullets...)
		}
	case SectionProjects:
		for _, p := range doc.Projects {
			out = append(append(out, p.Name+" · "+strings.Join(p.Tech, ", "), p.Date), p.Bullets...)
		}
	case SectionEducation:
		for _, e := range doc.Education {
			out = append(out, e.Degree+", "+e.Institution, e.Start+" – "+e.End, e.Grade)
		}
	case SectionSkills:
		if len(doc.Skills) > 0 {
			out = append(out, strings.Join(doc.Skills, ", "))
		}
	case SectionCertifications:
		out = append(out, doc.Certifications...)
	case SectionAchievements:
		out = append(out, doc.Achievements...)
	}
	if strings.TrimSpace(strings.Join(out, "")) == "" {
		return nil
	}

	return out
}

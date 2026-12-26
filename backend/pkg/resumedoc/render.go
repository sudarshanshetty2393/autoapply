package resumedoc

import (
	"bytes"
	"embed"
	"html/template"
	"regexp"
	"strings"
)

// Templates a resume can be built with: both one column, real text and standard fonts.
const (
	Classic = "CLASSIC" // serif headings, centred name
	Modern  = "MODERN"  // sans throughout, ink headings
)

// Latex looks like the LaTeX resumes engineers know; only the resume writer offers it.
const Latex = "LATEX"

// Templates lists the template keys of the builder and of tailored resumes; WriterTemplates the resume writer's.
var (
	Templates       = []string{Classic, Modern}
	WriterTemplates = []string{Latex, Classic, Modern}
)

//go:embed templates/resume.html
var templateFS embed.FS

var page = template.Must(template.New("resume.html").Funcs(template.FuncMap{
	"join": strings.Join,
	"rich": rich,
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
	if tmpl != Classic && tmpl != Latex {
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

var boldPart = regexp.MustCompile(`\*\*([^*]+)\*\*`)

// rich escapes a line and shows its **bold** parts in bold.
func rich(s string) template.HTML {
	return template.HTML(boldPart.ReplaceAllString(template.HTMLEscapeString(s), "<b>$1</b>")) //nolint:gosec // escaped just before
}

// Plain is a line without its **bold** marks.
func Plain(s string) string {
	return boldPart.ReplaceAllString(s, "$1")
}

// Plain is the doc without **bold** marks: what an ATS or the AI reads.
func (d Doc) Plain() Doc {
	c := d.Clone()
	each := func(list []string) {
		for i := range list {
			list[i] = Plain(list[i])
		}
	}
	c.Summary = Plain(c.Summary)
	for i := range c.Experience {
		r := &c.Experience[i]
		r.Title, r.Company, r.Location = Plain(r.Title), Plain(r.Company), Plain(r.Location)
		each(r.Bullets)
	}
	for i := range c.Projects {
		p := &c.Projects[i]
		p.Name = Plain(p.Name)
		each(p.Tech)
		each(p.Bullets)
	}
	for i := range c.Education {
		s := &c.Education[i]
		s.Degree, s.Institution, s.Grade = Plain(s.Degree), Plain(s.Institution), Plain(s.Grade)
	}
	each(c.Skills)
	each(c.Certifications)
	each(c.Achievements)
	for i := range c.Extra {
		each(c.Extra[i].Text)
		each(c.Extra[i].Items)
	}

	return c
}

// Heading is what a section's heading says: the user's own, or the standard one.
func (d Doc) Heading(section string) string {
	if e := d.ExtraOf(section); e != nil {
		return e.Title
	}
	if t := d.Titles[section]; t != "" {
		return t
	}

	return headingOf[section]
}

var headingOf = map[string]string{
	SectionSummary: "Summary", SectionExperience: "Experience", SectionProjects: "Projects", SectionEducation: "Education",
	SectionSkills: "Skills", SectionCertifications: "Certifications", SectionAchievements: "Achievements",
}

// Has reports whether a section has something in it.
func (d Doc) Has(section string) bool {
	switch section {
	case SectionSummary:
		return d.Summary != ""
	case SectionExperience:
		return len(d.Experience) > 0
	case SectionProjects:
		return len(d.Projects) > 0
	case SectionEducation:
		return len(d.Education) > 0
	case SectionSkills:
		return len(d.Skills) > 0
	case SectionCertifications:
		return len(d.Certifications) > 0
	case SectionAchievements:
		return len(d.Achievements) > 0
	default:
		e := d.ExtraOf(section)
		return e != nil && (e.Title != "" || len(e.Text) > 0 || len(e.Items) > 0)
	}
}

// PrintedHeadings are the headings the templates print, for the sections that have something in them.
func (d Doc) PrintedHeadings(sections []string) []string {
	out := []string{}
	for _, s := range sections {
		if d.Has(s) {
			out = append(out, d.Heading(s))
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
			line(doc.Heading(s))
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
		if len(doc.SkillGroups) > 0 {
			for _, g := range doc.SkillGroups {
				out = append(out, strings.TrimPrefix(g.Label+": ", ": ")+strings.Join(g.Skills, ", "))
			}
		} else if len(doc.Skills) > 0 {
			out = append(out, strings.Join(doc.Skills, ", "))
		}
	case SectionCertifications:
		out = append(out, doc.Certifications...)
	case SectionAchievements:
		out = append(out, doc.Achievements...)
	default:
		if e := doc.ExtraOf(section); e != nil {
			out = append(append(out, e.Text...), e.Items...)
		}
	}
	if strings.TrimSpace(strings.Join(out, "")) == "" {
		return nil
	}

	return out
}

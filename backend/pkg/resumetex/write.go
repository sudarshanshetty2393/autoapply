package resumetex

import (
	_ "embed"
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

var boldPart = regexp.MustCompile(`\*\*([^*]+)\*\*`)

var escaper = strings.NewReplacer(
	`\`, `\textbackslash{}`, "&", `\&`, "%", `\%`, "$", `\$`, "#", `\#`, "_", `\_`, "{", `\{`, "}", `\}`,
	"~", `\textasciitilde{}`, "^", `\textasciicircum{}`, "—", "---", "–", "--",
)

func tex(s string) string {
	s = oneLine(s)
	for range 2 { // twice, for the overlapping pairs of a longer run
		s = strings.ReplaceAll(s, "--", "-\x00-") // LaTeX makes a dash of two hyphens
	}
	s = strings.ReplaceAll(boldPart.ReplaceAllString(escaper.Replace(s), `\textbf{$1}`), "\x00", "{}")
	if strings.HasPrefix(s, "[") { // after \item it would be read as its label
		s = "{[}" + s[1:]
	}

	return s
}

// Write is the source of a resume; Parse reads it back to the same resume.
func Write(c resumedoc.Contact, d resumedoc.Doc) string { //nolint:gocyclo // one case per section
	var b strings.Builder
	cmd := func(name string, args ...string) {
		b.WriteString(`\` + name)
		for _, a := range args {
			b.WriteString("{" + tex(a) + "}")
		}
		b.WriteByte('\n')
	}
	items := func(list []string) {
		if len(list) == 0 {
			return
		}
		b.WriteString("\\begin{itemize}\n")
		for _, s := range list {
			b.WriteString(`  \item ` + tex(s) + "\n")
		}
		b.WriteString("\\end{itemize}\n")
	}

	cmd("name", c.Name)
	for _, f := range [][2]string{{"email", c.Email}, {"phone", c.Phone}, {"location", c.Location}} {
		if f[1] != "" {
			cmd(f[0], f[1])
		}
	}
	for _, l := range c.Links {
		cmd("link", l)
	}

	for _, key := range d.Order(nil) {
		if !d.Has(key) {
			continue
		}
		b.WriteByte('\n')
		title := d.Heading(key)
		if d.ExtraOf(key) != nil && sectionKey(title) != "" {
			cmd("ownsection", title)
		} else {
			cmd("section", title)
		}
		switch key {
		case resumedoc.SectionSummary:
			b.WriteString(tex(d.Summary) + "\n")
		case resumedoc.SectionExperience:
			for _, r := range d.Experience {
				cmd("role", r.Title, r.Company, r.Location, r.Start, r.End)
				items(r.Bullets)
			}
		case resumedoc.SectionProjects:
			for _, p := range d.Projects {
				cmd("project", p.Name, strings.Join(p.Tech, ", "), p.Date)
				items(p.Bullets)
			}
		case resumedoc.SectionEducation:
			for _, s := range d.Education {
				cmd("school", s.Degree, s.Institution, s.Start, s.End, s.Grade)
			}
		case resumedoc.SectionSkills:
			if len(d.SkillGroups) == 0 {
				b.WriteString(tex(strings.Join(d.Skills, ", ")) + "\n")
			}
			for _, g := range d.SkillGroups {
				cmd("skills", g.Label, strings.Join(g.Skills, ", "))
			}
		case resumedoc.SectionCertifications:
			items(d.Certifications)
		case resumedoc.SectionAchievements:
			items(d.Achievements)
		default:
			e := d.ExtraOf(key)
			for _, t := range e.Text {
				b.WriteString(tex(t) + "\n\n")
			}
			items(e.Items)
		}
	}

	return b.String()
}

//go:embed preamble.tex
var preamble string

// Standalone is the resume as a LaTeX file that compiles anywhere (Overleaf, TeX Live). It is written fresh from what
// the source says, so a stray & or _ can't stop it; a source that is already a whole LaTeX file is returned as it is.
func Standalone(source string) string {
	if indexOf([]rune(source), `\begin{document}`) >= 0 {
		return source
	}

	r := Parse(source)

	return preamble + "\n\\begin{document}\n\n" + strings.TrimSpace(Write(r.Contact, r.Doc)) + "\n\n\\end{document}\n"
}

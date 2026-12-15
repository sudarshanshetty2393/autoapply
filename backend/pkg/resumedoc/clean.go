package resumedoc

import "strings"

// Limits on a stored resume, so a runaway AI answer or a pasted essay can't grow it without end.
const (
	maxItems    = 40   // roles, projects, schools, skills, certifications…
	maxBullets  = 12   // per role or project
	maxText     = 600  // one line or bullet
	maxSummary  = 1200 // the summary
	maxHeadings = 15
)

// Clean trims every field, drops empty entries and caps list sizes.
func (d Doc) Clean() Doc {
	d.Summary = clip(strings.TrimSpace(d.Summary), maxSummary)
	d.Skills = cleanList(d.Skills, maxItems)
	d.Certifications = cleanList(d.Certifications, maxItems)
	d.Achievements = cleanList(d.Achievements, maxItems)
	d.Headings = cleanList(d.Headings, maxHeadings)
	d.Sections = cleanList(d.Sections, len(AllSections))

	roles := []Role{}
	for _, x := range d.Experience {
		x.Title, x.Company, x.Location = line(x.Title), line(x.Company), line(x.Location)
		x.Start, x.End = line(x.Start), line(x.End)
		x.Bullets = cleanList(x.Bullets, maxBullets)
		if (x.Title != "" || x.Company != "") && len(roles) < maxItems {
			roles = append(roles, x)
		}
	}
	d.Experience = roles

	projects := []Project{}
	for _, p := range d.Projects {
		p.Name, p.Date = line(p.Name), line(p.Date)
		p.Tech, p.Bullets = cleanList(p.Tech, maxItems), cleanList(p.Bullets, maxBullets)
		if (p.Name != "" || len(p.Bullets) > 0) && len(projects) < maxItems {
			projects = append(projects, p)
		}
	}
	d.Projects = projects

	schools := []School{}
	for _, s := range d.Education {
		s.Degree, s.Institution = line(s.Degree), line(s.Institution)
		s.Start, s.End, s.Grade = line(s.Start), line(s.End), line(s.Grade)
		if (s.Degree != "" || s.Institution != "") && len(schools) < maxItems {
			schools = append(schools, s)
		}
	}
	d.Education = schools

	return d
}

// line is one trimmed line of text: inner newlines become spaces.
func line(s string) string {
	return clip(strings.Join(strings.Fields(s), " "), maxText)
}

func cleanList(values []string, n int) []string {
	out := []string{}
	for _, v := range values {
		if v = line(v); v != "" && len(out) < n {
			out = append(out, v)
		}
	}

	return out
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}

	return s
}

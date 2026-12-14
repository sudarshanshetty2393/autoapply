package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

const (
	maxDocItems     = 40
	maxDocBullets   = 12
	maxDocText      = 600
	maxSummaryText  = 1200
	maxTypos        = 15
	structureChars  = 14000
	maxHeadings     = 15
	maxTypoWordSize = 40
)

// Typo is a misspelt word in a resume and its correct spelling.
type Typo struct {
	Wrong string `json:"wrong"`
	Right string `json:"right"`
}

// ResumeReading is a resume split into sections, with its spelling mistakes.
type ResumeReading struct {
	Doc      resumedoc.Doc
	Typos    []Typo
	Provider string
}

const structureResumeSystemPrompt = `You split a candidate's resume into sections for a resume checker and builder.
Contact details have been removed. Copy the resume's own words exactly: do not reword, shorten, fix, summarise or
add anything. A bullet is one line or sentence of the resume as written, without its bullet symbol.
summary: the resume's summary or objective paragraph as written, or "" if there is none.
skills: each skill listed in a skills section, as written.
experience: jobs and internships, newest first; title, company, location (or ""), start and end as written
  (e.g. "Jun 2023", "Present"), and the bullets under each.
projects: projects with name, the technologies the resume names for it, its date as written (or ""), and bullets.
education: degree, institution, start and end as written, grade (CGPA, percentage) as written or "".
certifications, achievements: one entry each, as written.
headings: every section heading exactly as the resume writes it, in order (e.g. "WORK EXPERIENCE", "About me").
typos: real spelling mistakes only (not names, technologies, abbreviations or Indian English spellings), each
  with its correction; empty if there are none.`

func structureResumeSchema() map[string]any {
	str := map[string]any{"type": "string"}
	list := map[string]any{"type": "array", "items": str}
	object := func(props map[string]any) map[string]any {
		required := make([]string, 0, len(props))
		for k := range props {
			required = append(required, k)
		}
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	arrayOf := func(item map[string]any) map[string]any { return map[string]any{"type": "array", "items": item} }

	return object(map[string]any{
		"summary": str,
		"skills":  list,
		"experience": arrayOf(object(map[string]any{
			"title": str, "company": str, "location": str, "start": str, "end": str, "bullets": list,
		})),
		"projects":       arrayOf(object(map[string]any{"name": str, "tech": list, "date": str, "bullets": list})),
		"education":      arrayOf(object(map[string]any{"degree": str, "institution": str, "start": str, "end": str, "grade": str})),
		"certifications": list,
		"achievements":   list,
		"headings":       list,
		"typos":          arrayOf(object(map[string]any{"wrong": str, "right": str})),
	})
}

// StructureResume splits a resume (already redacted) into sections and lists its spelling mistakes.
func (r *Router) StructureResume(ctx context.Context, text string) (ResumeReading, error) {
	if !r.HasLLM() {
		return ResumeReading{}, ErrNotConfigured
	}

	var out struct {
		resumedoc.Doc
		Typos []Typo `json:"typos"`
	}
	provider, err := r.structured(ctx, "resume sections", structureResumeSystemPrompt, truncate(text, structureChars),
		structureResumeSchema(), &out)
	if err != nil {
		return ResumeReading{}, err
	}

	doc := cleanDoc(out.Doc)
	if doc.Empty() {
		return ResumeReading{}, fmt.Errorf("%w: no sections found in the resume", ErrInvalidOutput)
	}

	return ResumeReading{Doc: doc, Typos: cleanTypos(out.Typos), Provider: provider}, nil
}

// cleanDoc trims every field and caps list sizes, so a runaway answer can't grow the stored document.
func cleanDoc(d resumedoc.Doc) resumedoc.Doc {
	d.Summary = clip(strings.TrimSpace(d.Summary), maxSummaryText)
	d.Skills = cleanList(d.Skills, maxDocItems)
	d.Certifications = cleanList(d.Certifications, maxDocItems)
	d.Achievements = cleanList(d.Achievements, maxDocItems)
	d.Headings = cleanList(d.Headings, maxHeadings)

	roles := d.Experience[:0]
	for _, x := range d.Experience {
		x.Title = clip(strings.TrimSpace(x.Title), maxDocText)
		x.Company = clip(strings.TrimSpace(x.Company), maxDocText)
		x.Location = strings.TrimSpace(x.Location)
		x.Start, x.End = strings.TrimSpace(x.Start), strings.TrimSpace(x.End)
		x.Bullets = cleanList(x.Bullets, maxDocBullets)
		if x.Title != "" || x.Company != "" {
			roles = append(roles, x)
		}
	}
	d.Experience = capped(roles, maxDocItems)

	projects := d.Projects[:0]
	for _, p := range d.Projects {
		p.Name, p.Date = clip(strings.TrimSpace(p.Name), maxDocText), strings.TrimSpace(p.Date)
		p.Tech, p.Bullets = cleanList(p.Tech, maxDocItems), cleanList(p.Bullets, maxDocBullets)
		if p.Name != "" || len(p.Bullets) > 0 {
			projects = append(projects, p)
		}
	}
	d.Projects = capped(projects, maxDocItems)

	schools := d.Education[:0]
	for _, s := range d.Education {
		s.Degree, s.Institution = clip(strings.TrimSpace(s.Degree), maxDocText), clip(strings.TrimSpace(s.Institution), maxDocText)
		s.Start, s.End, s.Grade = strings.TrimSpace(s.Start), strings.TrimSpace(s.End), strings.TrimSpace(s.Grade)
		if s.Degree != "" || s.Institution != "" {
			schools = append(schools, s)
		}
	}
	d.Education = capped(schools, maxDocItems)

	return d
}

func cleanList(values []string, n int) []string {
	out := []string{}
	for _, v := range values {
		if v = clip(strings.TrimSpace(v), maxDocText); v != "" && len(out) < n {
			out = append(out, v)
		}
	}

	return out
}

func capped[T any](list []T, n int) []T {
	if len(list) > n {
		return list[:n]
	}
	if list == nil {
		return []T{}
	}

	return list
}

func cleanTypos(typos []Typo) []Typo {
	out := []Typo{}
	for _, t := range typos {
		t.Wrong, t.Right = strings.TrimSpace(t.Wrong), strings.TrimSpace(t.Right)
		if t.Wrong == "" || t.Right == "" || strings.EqualFold(t.Wrong, t.Right) || len(t.Wrong) > maxTypoWordSize {
			continue
		}
		if len(out) < maxTypos {
			out = append(out, t)
		}
	}

	return out
}

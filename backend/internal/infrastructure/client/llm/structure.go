package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

const (
	maxTypos        = 15
	structureChars  = 14000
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

	doc := out.Clean()
	if doc.Empty() {
		return ResumeReading{}, fmt.Errorf("%w: no sections found in the resume", ErrInvalidOutput)
	}

	return ResumeReading{Doc: doc, Typos: cleanTypos(out.Typos), Provider: provider}, nil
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

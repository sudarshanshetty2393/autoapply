package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

const rewriteSystemPrompt = `You improve the wording of a candidate's resume for applicant tracking systems and recruiters.
Strict rules — a fact check rejects any line that breaks them:
- Use only facts in the resume. Never add a number, metric, tool, technology, company, product or achievement that
  is not written there. If a bullet has no result, do not invent one: make it clear and specific instead.
- Keep every bullet's meaning; rewrite each one, keeping its id.
- Start each bullet with a strong past-tense action verb (present tense only for a current role is fine too):
  Built, Designed, Reduced, Led, Automated, Migrated… Never "Worked on", "Responsible for", "Helped".
- Put the result first when the bullet has one. One line, at most 28 words. No first person (I, my, me).
- Never overstate the candidate's part: if the resume says they helped, assisted or worked with a team, keep that
  ("with the team", "as part of a team of…"); never turn a team result into theirs alone.
- No filler or clichés: passionate, hard-working, team player, go-getter, results-driven, synergy, dynamic.
- Use the exact skill names from the resume. Where a skill from "Skills employers ask for" is already in the
  resume, name it exactly in the bullet that used it.
summary: 2–3 plain lines about the work the candidate does and their strongest skills, from the resume only (no
adjectives the resume doesn't support, like "high-throughput" or "expert"); "" if the resume gives too little.
skills: the resume's own skills, most relevant to the jobs first. Add none.`

func rewriteSchema() map[string]any {
	str := map[string]any{"type": "string"}
	bullet := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"id": str, "text": str},
		"required":             []string{"id", "text"},
		"additionalProperties": false,
	}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"summary": str,
			"skills":  map[string]any{"type": "array", "items": str},
			"bullets": map[string]any{"type": "array", "items": bullet},
		},
		"required":             []string{"summary", "skills", "bullets"},
		"additionalProperties": false,
	}
}

// RewriteResume asks the AI to reword the resume's summary and bullets and order its skills. The answer is a
// proposal only: resumedoc.Apply keeps what the original resume supports.
func (r *Router) RewriteResume(ctx context.Context, doc resumedoc.Doc, wanted []string) (resumedoc.Rewrite, string, error) {
	if !r.HasLLM() {
		return resumedoc.Rewrite{}, "", ErrNotConfigured
	}

	return r.rewrite(ctx, "resume rewrite", rewriteSystemPrompt, rewritePrompt(doc, wanted))
}

// rewrite runs one rewording call and reads its answer.
func (r *Router) rewrite(ctx context.Context, what string, system string, prompt string) (resumedoc.Rewrite, string, error) {
	var out struct {
		Summary string   `json:"summary"`
		Skills  []string `json:"skills"`
		Bullets []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"bullets"`
	}
	provider, err := r.structured(ctx, what, system, prompt, rewriteSchema(), &out)
	if err != nil {
		return resumedoc.Rewrite{}, "", err
	}

	rw := resumedoc.Rewrite{Summary: out.Summary, Skills: out.Skills, Bullets: map[string]string{}}
	for _, b := range out.Bullets {
		rw.Bullets[strings.TrimSpace(b.ID)] = b.Text
	}

	return rw, provider, nil
}

// rewritePrompt lays the resume out with an id on every bullet.
func rewritePrompt(doc resumedoc.Doc, wanted []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Summary: %s\n", doc.Summary)
	fmt.Fprintf(&b, "Skills: %s\n", strings.Join(doc.Skills, ", "))
	if len(wanted) > 0 {
		fmt.Fprintf(&b, "Skills employers ask for (use only those the resume already has): %s\n", strings.Join(wanted, ", "))
	}
	for i, role := range doc.Experience {
		fmt.Fprintf(&b, "\nJob %d: %s at %s (%s – %s)\n", i+1, role.Title, role.Company, role.Start, role.End)
		for j, bullet := range role.Bullets {
			fmt.Fprintf(&b, "%s: %s\n", resumedoc.BulletID('E', i, j), bullet)
		}
	}
	for i, p := range doc.Projects {
		fmt.Fprintf(&b, "\nProject %d: %s (%s)\n", i+1, p.Name, strings.Join(p.Tech, ", "))
		for j, bullet := range p.Bullets {
			fmt.Fprintf(&b, "%s: %s\n", resumedoc.BulletID('P', i, j), bullet)
		}
	}
	for _, s := range doc.Education {
		fmt.Fprintf(&b, "\nEducation: %s, %s\n", s.Degree, s.Institution)
	}

	return truncate(b.String(), structureChars)
}

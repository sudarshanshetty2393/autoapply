package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// TailorJob is what the tailoring knows about one job: its title and the skills it asks for.
type TailorJob struct {
	Title      string
	MustHave   []string
	NiceToHave []string
}

const tailorSystemPrompt = rewriteSystemPrompt + `
You are tailoring this resume for one job. Lead with what that job needs: in the summary, the candidate's work and
skills closest to the job; in each bullet, the part of the work the job cares about, using the job's words for a
skill only when the resume already shows that skill. Order the skills with the job's skills the resume has first.
Never add a skill the resume doesn't show, even if the job asks for it: a missing skill stays missing.`

// TailorResume rewords the resume for one job. Like RewriteResume, the answer is only a proposal: resumedoc.Apply
// keeps what the original resume supports.
func (r *Router) TailorResume(ctx context.Context, doc resumedoc.Doc, job TailorJob) (resumedoc.Rewrite, string, error) {
	if !r.HasLLM() {
		return resumedoc.Rewrite{}, "", ErrNotConfigured
	}

	var b strings.Builder
	fmt.Fprintf(&b, "The job: %s\n", job.Title)
	if len(job.MustHave) > 0 {
		fmt.Fprintf(&b, "It requires: %s\n", strings.Join(job.MustHave, ", "))
	}
	if len(job.NiceToHave) > 0 {
		fmt.Fprintf(&b, "Nice to have: %s\n", strings.Join(job.NiceToHave, ", "))
	}
	b.WriteString("\nThe resume:\n")
	b.WriteString(rewritePrompt(doc, nil))

	return r.rewrite(ctx, "resume tailoring", tailorSystemPrompt, b.String())
}

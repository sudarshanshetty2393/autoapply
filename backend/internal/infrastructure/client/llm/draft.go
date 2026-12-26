package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// Kinds of draft.
const (
	DraftCoverLetter    = "COVER_LETTER"
	DraftWhyRole        = "WHY_ROLE"
	DraftLinkedInNote   = "LINKEDIN_NOTE"
	DraftReferralEmail  = "REFERRAL_EMAIL"
	DraftRecruiterEmail = "RECRUITER_EMAIL"
)

const (
	draftJobChars   = 5000
	linkedInNoteMax = 260 // LinkedIn allows 300 characters in a connection note; the greeting needs some
)

// DraftRequest asks for a text about one job, written from a resume (contact details not included).
type DraftRequest struct {
	Kind     string
	Doc      resumedoc.Doc
	JobTitle string
	Company  string
	JD       string
	Avoid    []string // skills the job asks for that the resume does not show
}

// Draft is the text without greeting or sign-off.
type Draft struct {
	Body string `json:"body"`
}

const draftSystemPrompt = `You write short, honest job-application texts in the candidate's voice (first person).
Strict rules; a fact check deletes any sentence that breaks them:
- Every fact about the candidate comes from the resume. Never add a number, skill, tool, employer, product or
  achievement it doesn't have, and never claim a skill the job wants but the resume lacks (just don't mention it).
- Write numbers in digits exactly as the resume does ("20,000", "35%"), never in words.
- Name skills with the resume's own words, not a broader or newer term for them.
- Each sentence stands on its own (no "also", "this", "both") so that one can be removed.
- Say something specific: name one or two real things from the resume that matter for this job and why.
- Never claim to use, love or have followed the company, and never state facts about it beyond the job text.
- Plain words, short sentences. No clichés (passionate, thrilled, excited, dream, perfect fit, hard-working, leverage),
  no flattery, no exclamation marks, no lists, no placeholders like [Name].
- Write only the body: no greeting, no sign-off, no subject. They are added afterwards.
What to write: `

var draftAsk = map[string]string{
	DraftCoverLetter: "a cover letter of 3 short paragraphs, 120-170 words: what the candidate does and the role applied for; " +
		"the most relevant work and its result; what they would bring, and that they are glad to talk.",
	DraftWhyRole: "an answer to \"Why are you interested in this role?\", 60-90 words: what in this job's work matches what the " +
		"candidate has done, and what they want to do more of.",
	DraftLinkedInNote: "a LinkedIn connection note to an employee, at most 240 characters in all: who the candidate is in a few words, " +
		"the role they are applying for, and whether the person would be open to referring them or sharing a tip.",
	DraftReferralEmail: "a message to an employee the candidate doesn't know, 70-100 words: the role, two facts that make the candidate " +
		"worth referring, a polite ask for a referral if they feel comfortable, and an easy way out (a pointer is welcome too).",
	DraftRecruiterEmail: "a message to a recruiter, 60-90 words: the role, two facts that show fit, and one question: whether the role is " +
		"still open and what the next step is.",
}

// WriteDraft writes a text for a job. It is a proposal: resumedoc.CheckText takes out what the resume doesn't support.
func (r *Router) WriteDraft(ctx context.Context, req DraftRequest) (Draft, string, error) {
	if !r.HasLLM() {
		return Draft{}, "", ErrNotConfigured
	}
	ask, ok := draftAsk[req.Kind]
	if !ok {
		return Draft{}, "", fmt.Errorf("unknown draft %q", req.Kind)
	}

	schema := map[string]any{
		"type": "object", "properties": map[string]any{"body": map[string]any{"type": "string"}},
		"required": []string{"body"}, "additionalProperties": false,
	}
	user := fmt.Sprintf("THE JOB: %s at %s\n%s\n\nTHE RESUME\n%s", req.JobTitle, req.Company, truncate(req.JD, draftJobChars),
		rewritePrompt(req.Doc, nil))
	if len(req.Avoid) > 0 {
		user += "\n\nNOT IN THE RESUME, never mention: " + strings.Join(req.Avoid, ", ")
	}

	var out Draft
	provider, err := r.structured(ctx, "draft", draftSystemPrompt+ask, user, schema, &out)
	if err != nil {
		return Draft{}, "", err
	}
	out.Body = strings.TrimSpace(plainText.Replace(out.Body))
	if out.Body == "" {
		return Draft{}, "", fmt.Errorf("%w: empty draft", ErrInvalidOutput)
	}
	if req.Kind == DraftLinkedInNote {
		out.Body = shortNote(out.Body)
	}

	return out, provider, nil
}

// shortNote keeps a note within LinkedIn's limit by dropping whole sentences from its end (the ask, usually the last,
// stays when it can: the sentence before it goes first).
func shortNote(body string) string {
	parts := strings.SplitAfter(strings.Join(strings.Fields(body), " "), ". ")
	for len([]rune(strings.Join(parts, ""))) > linkedInNoteMax && len(parts) > 1 {
		drop := max(len(parts)-2, 0) //nolint:mnd // the one before the ask
		parts = append(parts[:drop], parts[drop+1:]...)
	}

	return clip(strings.TrimSpace(strings.Join(parts, "")), linkedInNoteMax)
}

// plainText turns the typographic hyphens and narrow spaces some models write ("full‑stack", "35 %") into plain ones.
var plainText = strings.NewReplacer("\u2010", "-", "\u2011", "-", "\u202f%", "%", "\u00a0%", "%", "\u202f", " ",
	"\u2009", " ", "\u00a0", " ")

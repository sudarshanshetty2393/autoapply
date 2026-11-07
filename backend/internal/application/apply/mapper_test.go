package apply

import (
	"context"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
)

func TestKeyForLabel(t *testing.T) {
	cases := map[string]string{
		"First Name*":                           keyFirstName,
		"Last Name":                             keyLastName,
		"Preferred Name":                        keyPreferredName,
		"Full name ✱":                           keyFullName,
		"Email":                                 keyEmail,
		"Phone":                                 keyPhone,
		"LinkedIn Profile":                      keyLinkedin,
		"GitHub URL":                            keyGithub,
		"Current Company":                       keyCompany,
		"Current CTC (in LPA)":                  keyCurrentCtc,
		"Expected Compensation (Yearly)":        keyExpectedCtc,
		"Notice Period (In days)":               keyNoticeDays,
		"Total Years of experience":             keyTotalExp,
		"Are you willing to relocate?":          keyRelocate,
		"Will you require sponsorship?":         keySponsorship,
		"Do you require sponsorship in the US?": "",
		"Gender":                                keyGender,
		"If yes, please describe:":              "",
		"Why do you want to join us?":           "",
		"Name Pronunciation":                    "",
		"University":                            keyUniversity,
		"Name of the University":                keyUniversity,
		"School":                                keyCollege,
		"College Name":                          keyCollege,
	}

	for label, want := range cases {
		if got := keyForLabel(label); got != want {
			t.Errorf("keyForLabel(%q) = %q, want %q", label, got, want)
		}
	}
}

func TestSkillInLabel(t *testing.T) {
	cases := map[string]string{
		"How many years of experience do you have with Golang?": "golang",
		"Years of professional experience in Kubernetes":        "kubernetes",
		"Total years of experience":                             "",
	}

	for label, want := range cases {
		if got := skillInLabel(label); got != want {
			t.Errorf("skillInLabel(%q) = %q, want %q", label, got, want)
		}
	}
}

func TestMapperResolve(t *testing.T) {
	m := liveMapper("Razorpay")
	m.threshold = 0.75

	fields := []applier.Field{
		{Ref: "a", Label: "First Name", Kind: applier.KindText, Required: true},
		{Ref: "b", Label: "How many years of experience do you have with Golang?", Kind: applier.KindText, Required: true},
		{Ref: "c", Label: "Have you applied to Razorpay before?", Kind: applier.KindRadio, Required: true, Options: []string{"Yes", "No"}},
		{Ref: "d", Label: "Are you based out of Bangalore?", Kind: applier.KindRadio, Required: true, Options: []string{"Yes", "No"}},
		{Ref: "e", Label: "I agree to the privacy policy", Kind: applier.KindCheckbox, Required: true, Options: []string{"I agree"}},
		{Ref: "f", Label: "Pronouns", Kind: applier.KindSelect, Required: true, Options: []string{"He/him", "She/her"}},
		{Ref: "g", Label: "Twitter", Kind: applier.KindText},
		{Ref: "h", Label: "Cover letter", Kind: applier.KindFile, Key: applier.KeyCoverLetter},
		{Ref: "i", Label: "Current CTC (in LPA)", Kind: applier.KindText, Required: true},
		{Ref: "j", Label: "Gender", Kind: applier.KindSelect, Options: []string{"Male", "Female", "Decline to self-identify"}},
	}

	res := m.Resolve(context.Background(), fields)

	want := map[string]string{"a": "Test", "b": "3", "c": "No", "d": "Yes", "i": "18", "j": "Decline to self-identify"}
	for ref, text := range want {
		if got := res.Values[ref].Text; got != text {
			t.Errorf("field %s = %q, want %q", ref, got, text)
		}
	}

	var missing []string
	for _, f := range res.Missing {
		missing = append(missing, f.Ref)
	}
	// e has no saved consent answer and f no pronouns: never guessed; g and h are optional
	if strings.Join(missing, ",") != "e,f" {
		t.Fatalf("missing = %v, want e,f", missing)
	}

	m.answers = append(m.answers, entity.Answer{Key: "consent", Question: "I agree to the privacy policy", Value: "Yes"})
	if v, ok := m.valueFor(context.Background(), fields[4]); !ok || v.Choices[0] != "I agree" {
		t.Fatalf("consent checkbox = %+v, %t", v, ok)
	}
}

func TestCollegeAndUniversityFields(t *testing.T) {
	ctx := context.Background()
	m := liveMapper("Rubrik")
	college, university := "B.M.S. Institute of Technology and Management", "Visvesvaraya Technological University"
	m.profile.College, m.profile.University = &college, &university

	// a fixed list without either: "Other"
	uni := applier.Field{
		Ref: "u", Label: "University", Kind: applier.KindSelect, Required: true,
		Options: []string{"IIT", "NIT", "BITS", "NSUT", "DTU", "Other"},
	}
	if v, ok := m.valueFor(ctx, uni); !ok || v.Text != "Other" {
		t.Errorf("university select = %+v, %t; want Other", v, ok)
	}

	// a list that has the university: picked
	uni.Options = []string{"Anna University", "Visvesvaraya Technological University", "Other"}
	if v, ok := m.valueFor(ctx, uni); !ok || v.Text != university {
		t.Errorf("university select = %+v, %t; want %s", v, ok, university)
	}

	// a searched dropdown (options cut off): the college is typed, then the university, then "Other"
	school := applier.Field{Ref: "s", Label: "School", Kind: applier.KindCombobox, Required: true}
	v, ok := m.valueFor(ctx, school)
	if !ok || v.Text != college || strings.Join(v.Alternates, "|") != university+"|Other" {
		t.Errorf("school search = %+v, %t", v, ok)
	}

	// only a college saved: a University text box gets the college
	m.profile.University = nil
	if v, ok := m.valueFor(ctx, applier.Field{Ref: "t", Label: "University", Kind: applier.KindText}); !ok || v.Text != college {
		t.Errorf("university text = %+v, %t; want the college", v, ok)
	}

	// neither saved: no "Other" guess, the user is asked
	m.profile.College = nil
	m.fieldAI = nil
	if v, ok := m.valueFor(ctx, school); ok {
		t.Errorf("school with nothing saved = %+v; want a question", v)
	}
}

func TestAnswerVariants(t *testing.T) {
	m := liveMapper("Acme")
	m.answers = []entity.Answer{{
		Key: "about_me", Question: "Tell us about yourself", Value: "general",
		Variants: entity.StringMap{"Backend": "backend text"},
	}}

	if got := m.answerText(m.answers[0]); got != "general" {
		t.Fatalf("no variant: %q", got)
	}

	m.variants = []string{"backend"}
	if got := m.answerText(m.answers[0]); got != "backend text" {
		t.Fatalf("variant: %q", got)
	}
}

func TestQuestionKeys(t *testing.T) {
	if a, b := QuestionKey("Why do you want to join Razorpay?", "Razorpay"), QuestionKey("Why do you want to join Swiggy?", "Swiggy"); a != b {
		t.Fatalf("company names should not change the key: %q vs %q", a, b)
	}

	key := answerKeyFor(QuestionKey("How did you first learn about Affirm as an employer and why did you decide to apply here?", "Affirm"))
	if len(key) > 50 || !strings.HasPrefix(key, "q_how_did_you_first_learn_") {
		t.Fatalf("answer key %q", key)
	}

	if got := questionText("Have you worked at Affirm before?", "affirm"); got != "Have you worked at this company before?" {
		t.Fatalf("questionText = %q", got)
	}
}

func TestCtcFormat(t *testing.T) {
	lpa := 18.5
	cases := map[string]applier.Field{
		"18.5":     {Label: "Current CTC (LPA)"},
		"1850000":  {Label: "Current CTC", InputType: "number"},
		"18.5 LPA": {Label: "Current compensation"},
	}

	for want, f := range cases {
		if got := ctc(&lpa, f); got != want {
			t.Errorf("ctc for %q = %q, want %q", f.Label, got, want)
		}
	}
}

// fakeAI maps every label to one key, like an over-eager model would.
type fakeAI struct {
	key   string
	calls int
}

func (f *fakeAI) CanMapFields() bool { return true }

func (f *fakeAI) MapField(context.Context, string, []string) (string, error) {
	f.calls++
	return f.key, nil
}

func TestAIOnlyForRequiredFieldsAndNeverForFollowUps(t *testing.T) {
	m := liveMapper("Okta")
	ai := &fakeAI{key: keyFullName}
	m.fieldAI = ai

	fields := []applier.Field{
		{Ref: "a", Label: "If yes, please identify name of person / vendor", Kind: applier.KindText},
		{Ref: "b", Label: "If yes, please describe:", Kind: applier.KindText, Required: true},
		{Ref: "c", Label: "Anything else we should know?", Kind: applier.KindTextarea},
		{Ref: "d", Label: "Name as on your government ID", Kind: applier.KindText, Required: true},
	}

	res := m.Resolve(context.Background(), fields)

	if _, ok := res.Values["a"]; ok {
		t.Fatal("an optional follow-up must stay blank")
	}
	if _, ok := res.Values["b"]; ok {
		t.Fatal("a follow-up is answered only from saved answers")
	}
	if _, ok := res.Values["c"]; ok {
		t.Fatal("the AI must not fill optional fields")
	}
	if res.Values["d"].Text != "Test Candidate" || res.Values["d"].Source != SourceAI {
		t.Fatalf("required field via AI = %+v", res.Values["d"])
	}
	if ai.calls != 1 {
		t.Fatalf("AI asked %d times, want only for the required non-follow-up field", ai.calls)
	}
	if len(res.Missing) != 1 || res.Missing[0].Ref != "b" {
		t.Fatalf("missing = %+v", res.Missing)
	}
}

package apply

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// parkedItem runs the bot into a question it can't answer, so the job waits in the manual list; it returns the
// item's id.
func (f *fixture) parkedItem(t *testing.T) string {
	t.Helper()

	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{
		{Ref: "b", Label: "Why ApplyCo?", Kind: applier.KindTextarea, Required: true},
	}}
	must(t, f.run(t, false))

	list, err := f.svc.ListManual(context.Background(), f.user.ID, ListManualRequest{Status: "PENDING"})
	must(t, err)
	if len(list.Items) != 1 {
		t.Fatalf("manual list = %+v", list.Items)
	}

	return list.Items[0].Id
}

func TestResolveFieldsForAWorkdayStep(t *testing.T) {
	f := setup(t)
	id := f.parkedItem(t)

	must(t, f.tx.Model(&entity.Profile{}).Where("user_id = ?", f.user.ID).Updates(map[string]any{
		"phone_country_code": "+91", "phone_number": "9000000000", "college": "RV College of Engineering",
		"university": "Visvesvaraya Technological University", "degree": "B.E.", "graduation_year": 2025,
		"current_company": "Acme Payments", "current_title": "Software Engineer",
	}).Error)
	f.svc.now = func() time.Time { return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC) }

	yesNo := []string{"Yes", "No"}
	resp, err := f.svc.ResolveFields(context.Background(), f.user.ID, id, ResolveFieldsRequest{Step: "My Information", Fields: []ExtensionField{
		{Ref: "consent", Label: "I have read and consent to the terms and conditions", Kind: "checkbox", Options: []string{"Yes"}, Required: true},
		{Ref: "resume", Label: "Upload your resume", Kind: "file", Required: true},
		{Ref: "cover", Label: "Cover Letter", Kind: "file"},
		{Ref: "extra", Label: "Additional Attachments", Kind: "file"},
		{Ref: "first", Label: "Given Name(s)", Kind: "text", Required: true},
		{Ref: "hear", Label: "How Did You Hear About Us?", Kind: "multiselect", Required: true},
		{Ref: "former", Label: "Have you previously worked for ApplyCo?", Kind: "radio", Options: yesNo, Required: true},
		{Ref: "device", Label: "Phone Device Type", Kind: "select", Options: []string{"Landline", "Mobile"}, Required: true},
		{Ref: "code", Label: "Country Phone Code", Kind: "multiselect", Required: true},
		{Ref: "phone", Label: "Phone Number", Kind: "text", Required: true},
		{Ref: "mobile", Label: "Mobile Phone", Kind: "text"},
		{Ref: "currency", Label: "Currency", Kind: "select", Options: []string{"AFN", "INR", "USD"}},
		{Ref: "school", Label: "School or University", Section: "Education 1", Kind: "multiselect", Required: true},
		{Ref: "degree", Label: "Degree", Section: "Education 1", Kind: "select", Options: []string{"B.E.", "M.Tech"}, Value: "M.Tech", Required: true},
		{Ref: "grad", Label: "To (Actual or Expected)", Section: "Education 1", Kind: "date", Required: true},
		{Ref: "title1", Label: "Job Title", Section: "Work Experience 1", Kind: "text", Value: "Backend Developer", Required: true},
		{Ref: "title2", Label: "Job Title", Section: "Work Experience 2", Kind: "text", Required: true},
		{Ref: "from1", Label: "From", Section: "Work Experience 1", Kind: "date", Required: true},
		{Ref: "skills", Label: "Type to Add Skills", Section: "Skills", Kind: "multiselect"},
		{Ref: "why", Label: "Why do you want to join us?", Kind: "textarea", Required: true},
		{Ref: "fav", Label: "Favourite colour", Kind: "text"},
		{Ref: "date", Label: "Date", Section: "Self Identify", Kind: "date", Required: true},
		{Ref: "hereby", Label: "I hereby declare that the information given is true", Kind: "checkbox", Required: true},
		{Ref: "bycheck", Label: "By checking this box you allow a background check", Kind: "checkbox", Options: []string{"Yes"}},
		{Ref: "current", Label: "I currently work here", Section: "Work Experience 1", Kind: "checkbox"},
		{Ref: "consentradio", Label: "Do you consent to a background check?", Kind: "radio", Options: yesNo, Required: true},
	}})
	must(t, err)

	got := map[string]ResolvedField{}
	for _, r := range resp.Fields {
		got[r.Ref] = r
	}
	if resp.ResumeName != "Asha Rao.pdf" || resp.ResumeURL != "/api/v1/extension/queue/"+id+"/resume" || len(got) != 26 {
		t.Fatalf("response = %+v", resp)
	}

	want := []struct {
		ref, status, text string
	}{
		{"consent", FieldYours, ""},
		{"resume", FieldFilled, "Asha Rao.pdf"},
		{"cover", FieldSkipped, ""},
		{"extra", FieldSkipped, ""},
		{"first", FieldFilled, "Asha"},
		{"hear", FieldCheck, "Company Website"},
		{"former", FieldCheck, "No"},
		{"device", FieldFilled, "Mobile"},
		{"code", FieldFilled, "India"},
		{"phone", FieldFilled, "9000000000"},
		{"mobile", FieldFilled, "9000000000"},
		{"currency", FieldFilled, "INR"},
		{"school", FieldFilled, "RV College of Engineering"},
		{"degree", FieldCheck, "B.E."},
		{"grad", FieldFilled, "2025"},
		{"title1", FieldKept, ""},
		{"title2", FieldNeedsYou, ""},
		{"from1", FieldNeedsYou, ""},
		{"why", FieldNeedsYou, ""},
		{"fav", FieldSkipped, ""},
		{"date", FieldFilled, "12/08/2026"},
		{"hereby", FieldYours, ""},
		{"bycheck", FieldYours, ""},
		{"current", FieldSkipped, ""},
		{"consentradio", FieldYours, ""},
	}
	for _, w := range want {
		if r := got[w.ref]; r.Status != w.status || r.Text != w.text {
			t.Errorf("%s = %s %q (%s), want %s %q", w.ref, r.Status, r.Text, r.Note, w.status, w.text)
		}
	}

	if alts := got["hear"].Alternates; !slices.Contains(alts, "Job Board") || !slices.Contains(alts, "Other") {
		t.Errorf("source of application should offer other options to search: %v", alts)
	}
	if alts := got["school"].Alternates; !slices.Equal(alts, []string{"Visvesvaraya Technological University", "Other"}) {
		t.Errorf("school alternates = %v", alts)
	}
	if got["degree"].Note == "" {
		t.Error("a corrected value should say what it replaced")
	}
	if s := got["skills"]; s.Status != FieldFilled || !slices.Equal(s.Choices, []string{"Go"}) {
		t.Errorf("skills = %+v, want the resume's skills", s)
	}
}

func TestResolveFieldsAnswersFromTheAnswerBankAndKnowsFormerStaff(t *testing.T) {
	f := setup(t)
	id := f.parkedItem(t)

	must(t, f.tx.Model(&entity.Profile{}).Where("user_id = ?", f.user.ID).Update("current_company", "ApplyCo India").Error)
	must(t, f.tx.Create(&entity.Answer{
		UserId: f.user.ID, Key: "q_hear", Question: "How did you hear about this job?", Value: "LinkedIn", Type: "TEXT",
		Variants: entity.StringMap{},
	}).Error)

	resp, err := f.svc.ResolveFields(context.Background(), f.user.ID, id, ResolveFieldsRequest{Fields: []ExtensionField{
		{Ref: "hear", Label: "How did you hear about us?", Kind: "select", Options: []string{"Company Website", "LinkedIn"}, Required: true},
		{Ref: "former", Label: "Are you a current or former employee of ApplyCo?", Kind: "radio", Options: []string{"Yes", "No"}},
	}})
	must(t, err)

	if r := resp.Fields[0]; r.Status != FieldFilled || r.Text != "LinkedIn" || r.Source != SourceAnswerBank {
		t.Errorf("hear = %+v, want the saved answer", r)
	}
	if r := resp.Fields[1]; r.Text != "Yes" {
		t.Errorf("former employee = %+v, want Yes (works there now)", r)
	}
}

func TestPhoneNumberKeepsTheCountryCodeWithoutACodeField(t *testing.T) {
	f := setup(t)
	id := f.parkedItem(t)
	must(t, f.tx.Model(&entity.Profile{}).Where("user_id = ?", f.user.ID).Updates(map[string]any{
		"phone_country_code": "+91", "phone_number": "9000000000",
	}).Error)

	resp, err := f.svc.ResolveFields(context.Background(), f.user.ID, id, ResolveFieldsRequest{Fields: []ExtensionField{
		{Ref: "phone", Label: "Phone Number", Kind: "text", Required: true},
	}})
	must(t, err)
	if r := resp.Fields[0]; r.Text != "+91 9000000000" {
		t.Errorf("phone = %+v, want the number with its country code", r)
	}
}

func TestResolveFieldsNeedsAnOpenItem(t *testing.T) {
	f := setup(t)
	id := f.parkedItem(t)

	req := ResolveFieldsRequest{Fields: []ExtensionField{{Ref: "a", Label: "First Name", Kind: "text"}}}
	if _, err := f.svc.ResolveFields(context.Background(), "someone-else", id, req); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("another user's item: %v", err)
	}

	_, err := f.svc.CompleteFromExtension(context.Background(), f.user.ID, id, ExtensionCompleteRequest{})
	must(t, err)
	if _, err := f.svc.ResolveFields(context.Background(), f.user.ID, id, req); err == nil || err.Code != httperror.CONFLICT {
		t.Errorf("closed item: %v", err)
	}
}

func TestLookupFindsTheItemForAnApplicationPage(t *testing.T) {
	f := setup(t)
	jobPage := "https://acme.wd3.myworkdayjobs.com/en-US/External/job/Bengaluru/Software-Engineer_JR-101"
	must(t, f.tx.Model(&entity.Job{}).Where("id = ?", f.job.ID).Update("apply_url", jobPage).Error)
	id := f.parkedItem(t)

	other, otherMatch := f.otherMatch(t, 1, 70)
	must(t, f.tx.Model(&entity.Job{}).Where("id = ?", other.ID).Update("apply_url",
		"https://acme.wd3.myworkdayjobs.com/External/job/Pune/Data-Analyst_JR-202").Error)
	f.match = otherMatch
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{
		{Ref: "b", Label: "Why ApplyCo?", Kind: applier.KindTextarea, Required: true},
	}}
	must(t, f.run(t, false))

	resp, err := f.svc.LookupItem(context.Background(), f.user.ID,
		"https://acme.wd3.myworkdayjobs.com/External/job/Bengaluru/Software-Engineer_JR-101/apply/applyManually?source=x")
	must(t, err)
	if resp.Item == nil || resp.Item.Id != id {
		t.Fatalf("item = %+v, want %s", resp.Item, id)
	}
	if len(resp.SameSite) != 1 || resp.SameSite[0].Job.Id != other.ID {
		t.Errorf("same site = %+v, want the other Acme job", resp.SameSite)
	}

	must(t, f.tx.Model(&entity.ManualApplyItem{}).Where("id = ?", id).Update("status", "SNOOZED").Error)
	resp, err = f.svc.LookupItem(context.Background(), f.user.ID, jobPage)
	must(t, err)
	if resp.Item == nil || resp.Item.Id != id {
		t.Errorf("a snoozed item should still be found: %+v", resp.Item)
	}

	resp, err = f.svc.LookupItem(context.Background(), f.user.ID, "https://other.wd1.myworkdayjobs.com/External/job/X_JR-101")
	must(t, err)
	if resp.Item != nil || len(resp.SameSite) != 0 {
		t.Errorf("another site should match nothing: %+v", resp)
	}
	if len(resp.Open) != 2 {
		t.Errorf("with nothing on this site, every open item is offered: %+v", resp.Open)
	}

	if _, err := f.svc.LookupItem(context.Background(), f.user.ID, "not a url"); err == nil || err.Code != httperror.BAD_REQUEST {
		t.Errorf("bad url: %v", err)
	}
}

func TestSameJobPage(t *testing.T) {
	cases := []struct {
		a, b string
		same bool
	}{
		{"https://x.wd5.myworkdayjobs.com/en-US/Site/job/City/Title_R1/apply", "https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R1", true},
		{"https://x.wd5.myworkdayjobs.com/Site/details/Title_R1", "https://x.wd5.myworkdayjobs.com/en-GB/Site/job/City/Title_R1", true},
		{"https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R1", "https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R2", false},
		{"https://x.wd5.myworkdayjobs.com/Site", "https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R2", false},
		{"https://www.acme.com/careers/123", "https://acme.com/careers/123/apply", true},
		{"https://acme.keka.com/careers/jobdetails/40075", "https://acme.keka.com/careers/applyjob/40075", true},
		{"https://jobs.ashbyhq.com/acme/3763c791-a387-4078-9ca4-00cbfbf9b1a6/application", "https://jobs.ashbyhq.com/acme/3763c791-a387-4078-9ca4-00cbfbf9b1a6", true},
		{"https://jobs.lever.co/acme/d0704c83-8c0f-4545-8a40-eb48bcfec299/apply", "https://jobs.lever.co/acme/d0704c83-8c0f-4545-8a40-eb48bcfec299", true},
		{"https://acme.keka.com/careers/jobdetails/12", "https://acme.keka.com/careers/applyjob/12", false},
	}

	for _, tc := range cases {
		ha, pa, okA := jobPageKey(tc.a)
		hb, pb, okB := jobPageKey(tc.b)
		if got := okA && okB && ha == hb && sameJobPage(pa, pb); got != tc.same {
			t.Errorf("%s vs %s = %v, want %v", tc.a, tc.b, got, tc.same)
		}
	}
}

// hangingAI never answers until it is told to give up.
type hangingAI struct{}

func (hangingAI) CanMapFields() bool { return true }
func (hangingAI) MapField(ctx context.Context, _ string, _ []string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func TestASlowAIDoesNotKeepTheStepWaiting(t *testing.T) {
	f := setup(t)
	id := f.parkedItem(t)
	f.svc.fieldAI = hangingAI{}
	f.svc.settings.ExtensionAnswerTime = 300 * time.Millisecond

	start := time.Now()
	resp, err := f.svc.ResolveFields(context.Background(), f.user.ID, id, ResolveFieldsRequest{Fields: []ExtensionField{
		{Ref: "a", Label: "Describe your favourite project", Kind: "textarea", Required: true},
		{Ref: "b", Label: "What motivates you at work?", Kind: "textarea", Required: true},
		{Ref: "c", Label: "First Name", Kind: "text", Required: true},
	}})
	must(t, err)

	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("answers took %s; the AI's time limit should end the wait", took)
	}
	if resp.Fields[0].Status != FieldNeedsYou || resp.Fields[1].Status != FieldNeedsYou {
		t.Errorf("questions the AI never matched should need the user: %+v", resp.Fields[:2])
	}
	if resp.Fields[2].Status != FieldFilled || resp.Fields[2].Text != "Asha" {
		t.Errorf("answers that need no AI still come back: %+v", resp.Fields[2])
	}
}

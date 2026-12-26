package matching

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

func TestBlendFit(t *testing.T) {
	cases := []struct {
		quick  float64
		fit    int
		weight float64
		want   float64
	}{
		{80, 40, 0.5, 60}, {80, 40, 0, 80}, {80, 40, 1, 40}, {71.3, 90, 0.5, 80.7}, {80, 40, 3, 40},
	}
	for _, c := range cases {
		if got := blendFit(c.quick, c.fit, c.weight); got != c.want {
			t.Errorf("blendFit(%v, %d, %v) = %v, want %v", c.quick, c.fit, c.weight, got, c.want)
		}
	}
}

func TestApplyFitSkipsWeakFitsAndCountsReviews(t *testing.T) {
	s := &matchingService{settings: Settings{FitWeight: 0.5}}
	c := candidate()
	c.Job.ID = "J1"
	p := profile()
	u := user()
	out := &Outcome{Passed: true, Resume: &u.Resumes[0], Score: ScoreResult{Total: 70}}

	// no review yet: ask for one while the month's reviews last
	u.Reviews, u.ReviewsLeft = map[string]entity.FitReview{}, 1
	if skip, want := s.applyFit(c, out, p, u, "U1"); skip != nil || !want || u.ReviewsLeft != 0 {
		t.Fatalf("first job: skip %v, wants review %v, left %d", skip, want, u.ReviewsLeft)
	}
	if _, want := s.applyFit(c, &Outcome{Resume: &u.Resumes[0], Score: ScoreResult{Total: 70}}, p, u, "U1"); want {
		t.Error("asked for a review with none left this month")
	}

	// a weak review pulls the score below the minimum (60): the job is skipped and the reason says why
	u.Reviews["J1/V1"] = entity.FitReview{Score: 30, Verdict: llm.FitWeak, Gaps: []string{"Asks for 5 years of Java"}}
	out = &Outcome{Passed: true, Resume: &u.Resumes[0], Score: ScoreResult{Total: 70}}
	skip, _ := s.applyFit(c, out, p, u, "U1")
	if skip == nil || !strings.Contains(skip.Reason, "weak fit") || !strings.Contains(skip.Reason, "5 years of Java") {
		t.Fatalf("skip = %+v", skip)
	}

	// a strong one lifts it and is kept on the outcome
	u.Reviews["J1/V1"] = entity.FitReview{Score: 90, Verdict: llm.FitStrong}
	out = &Outcome{Passed: true, Resume: &u.Resumes[0], Score: ScoreResult{Total: 70}}
	if skip, _ := s.applyFit(c, out, p, u, "U1"); skip != nil || out.Score.Total != 80 || out.QuickScore != 70 || out.Fit == nil {
		t.Errorf("strong review: skip %v, outcome %+v", skip, out)
	}
}

// fitAnalyzer answers fit reviews with a fixed review; everything else is the keyword analyzer's job.
type fitAnalyzer struct {
	review llm.FitReview
	calls  int
	resume string
}

func (f *fitAnalyzer) HasLLM() bool   { return true }
func (f *fitAnalyzer) CanEmbed() bool { return false }
func (f *fitAnalyzer) AnalyzeJD(context.Context, string, string) (llm.JDAnalysis, error) {
	return llm.JDAnalysis{}, llm.ErrNotConfigured
}

func (f *fitAnalyzer) Embed(context.Context, string) ([]float32, error) {
	return nil, llm.ErrNotConfigured
}

func (f *fitAnalyzer) PickResume(context.Context, string, []llm.ResumeOption) (int, string, error) {
	return 0, "", llm.ErrNotConfigured
}

func (f *fitAnalyzer) ReviewFit(_ context.Context, _, _, _ string, resume string) (llm.FitReview, error) {
	f.calls++
	f.resume = resume
	return f.review, nil
}

func TestFitReviewFlow(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := context.Background()
	text := "Asha Rao\nasha@example.com\nBackend developer: Go, Kafka, PostgreSQL at Acme, 2024-2026."
	must(t, f.tx.Model(&entity.ResumeVersion{}).Where("user_id = ?", f.user.ID).Update("extracted_text", text).Error)
	must(t, f.tx.Model(&entity.User{}).Where("id = ?", f.user.ID).Update("name", "Asha Rao").Error)

	// analyse and match with the keyword reader: one match, no review asked (no AI)
	if err := f.svc.AnalyzeJob(ctx, f.jobs["good"].ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.MatchJobs(ctx, f.ids(), f.user.ID); err != nil {
		t.Fatal(err)
	}

	// with the AI and reviews to spare, re-matching asks for a review of the match
	ai := &fitAnalyzer{review: llm.FitReview{Score: 40, Verdict: llm.FitWeak, Reasons: []string{"Go and Kafka"}, Gaps: []string{"No Kubernetes"}}}
	f.svc.analyzer = ai
	f.svc.settings.FitReviewsPerMonth, f.svc.settings.FitWeight = 2, 0.5
	if err := f.svc.MatchJobs(ctx, []string{f.jobs["good"].ID}, f.user.ID); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(f.q.Kinds(), queue.KindFitReview) {
		t.Fatalf("no fit review queued: %v", f.q.Kinds())
	}

	matches, _ := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{})
	if matches.Total != 1 || matches.Matches[0].Fit != nil {
		t.Fatalf("before the review: %+v", matches)
	}
	quick := matches.Matches[0].Score

	args := queue.FitReviewArgs{UserId: f.user.ID, JobId: f.jobs["good"].ID, ResumeVersionId: matches.Matches[0].Resume.VersionId}
	if err := f.svc.ReviewFit(ctx, args); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ai.resume, "asha@example.com") || strings.Contains(ai.resume, "Asha") || !strings.Contains(ai.resume, "Kafka") {
		t.Errorf("the AI saw %q: contact details and name must be removed, the rest kept", ai.resume)
	}

	matches, _ = f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{})
	m := matches.Matches[0]
	if m.Fit == nil || m.Fit.Score != 40 || m.Fit.Gaps[0] != "No Kubernetes" || m.Score != blendFit(quick, 40, 0.5) {
		t.Errorf("after the review: score %v (quick %v), fit %+v", m.Score, quick, m.Fit)
	}

	// the same review is never asked twice
	if err := f.svc.ReviewFit(ctx, args); err != nil || ai.calls != 1 {
		t.Errorf("second review: err %v, AI calls %d", err, ai.calls)
	}

	// with the month's reviews used up, nothing is asked
	f.svc.settings.FitReviewsPerMonth = 1
	other := queue.FitReviewArgs{UserId: f.user.ID, JobId: f.jobs["java"].ID, ResumeVersionId: args.ResumeVersionId}
	if err := f.svc.ReviewFit(ctx, other); err != nil || ai.calls != 1 {
		t.Errorf("over the limit: err %v, AI calls %d", err, ai.calls)
	}
}

func TestAPickedJobFollowsTheResume(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := context.Background()
	var resume entity.Resume
	must(t, f.tx.Where("user_id = ?", f.user.ID).First(&resume).Error)
	m := entity.UserJobMatch{
		UserId: f.user.ID, JobId: f.jobs["good"].ID, CompanyId: f.jobs["good"].CompanyId, ResumeId: resume.ID,
		ResumeVersionId: *resume.CurrentVersionId, Status: matchstatusenum.REVIEW, Picked: true, DedupHash: "picked",
	}
	must(t, f.tx.Create(&m).Error)
	must(t, f.tx.Model(&m).Update("resume_version_id", "old-version").Error)
	if err := f.svc.RematchUser(ctx, f.user.ID); err != nil {
		t.Fatal(err.Message)
	}
	must(t, f.tx.First(&m, "id = ?", m.ID).Error)
	if m.ResumeVersionId != *resume.CurrentVersionId || m.Status != matchstatusenum.REVIEW {
		t.Errorf("version %s, status %s", m.ResumeVersionId, m.Status)
	}
}

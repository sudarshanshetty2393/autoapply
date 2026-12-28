package matching

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"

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

func TestApplyFitScoresWithoutDropping(t *testing.T) {
	s := &matchingService{settings: Settings{FitWeight: 0.5}, analyzer: &fitAnalyzer{}}
	c := candidate()
	c.Job.ID = "J1"
	p := profile()
	u := user()
	scored := func(total float64) *Outcome {
		return &Outcome{Passed: true, Resume: &u.Resumes[0], Score: ScoreResult{Total: total}}
	}

	// a job far from the resume stays a match but doesn't spend one of the month's reviews
	u.Reviews = map[string]entity.FitReview{}
	if s.applyFit(c, scored(20), p, u) {
		t.Fatal("a weak job asked for a review")
	}
	if !s.applyFit(c, scored(70), p, u) {
		t.Fatal("no review asked")
	}

	// a review moves the score, down or up, and is kept on the outcome
	for review, want := range map[int]float64{30: 50, 90: 80} {
		u.Reviews["J1/V1"] = entity.FitReview{Score: review, Verdict: llm.FitWeak}
		out := scored(70)
		if s.applyFit(c, out, p, u) || out.Score.Total != want || out.QuickScore != 70 || out.Fit == nil || !out.Passed {
			t.Errorf("review %d: outcome %+v", review, out)
		}
	}
}

func TestOnlyStrongEnoughMatchesQueueThemselves(t *testing.T) {
	bot := &matchingService{settings: Settings{BotEnabled: true}}
	p := entity.SearchProfile{MinMatchScore: 60, AutoApplyMinScore: 80}
	for _, tc := range []struct {
		mode  applymodeenum.ApplyMode
		score float64
		want  matchstatusenum.MatchStatus
	}{
		{applymodeenum.REVIEW_FIRST, 99, matchstatusenum.REVIEW},
		{applymodeenum.FULL_AUTO, 60, matchstatusenum.QUEUED},
		{applymodeenum.FULL_AUTO, 59, matchstatusenum.REVIEW},
		{applymodeenum.AUTO_ABOVE_SCORE, 80, matchstatusenum.QUEUED},
		{applymodeenum.AUTO_ABOVE_SCORE, 79, matchstatusenum.REVIEW},
	} {
		p.ApplyMode = tc.mode
		if got := bot.statusFor(p, Outcome{Score: ScoreResult{Total: tc.score}}); got != tc.want {
			t.Errorf("%s at %.0f: %s, want %s", tc.mode, tc.score, got, tc.want)
		}
	}
	p.ApplyMode = applymodeenum.FULL_AUTO
	if got := bot.statusFor(p, Outcome{Score: ScoreResult{Total: 90}, Ctc: CtcResult{ForceReview: true}}); got != matchstatusenum.REVIEW {
		t.Errorf("an unknown salary the user wants to see: %s", got)
	}
	off := &matchingService{}
	if got := off.statusFor(p, Outcome{Score: ScoreResult{Total: 90}}); got != matchstatusenum.REVIEW {
		t.Errorf("with the bot off = %s, want every match to wait for the user", got)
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
	f.svc.settings.FitWeight = 0.5
	if err := f.svc.MatchJobs(ctx, []string{f.jobs["good"].ID}, f.user.ID); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(f.q.Kinds(), queue.KindReviewBest) || slices.Contains(f.q.Kinds(), queue.KindFitReview) {
		t.Fatalf("the best matches must be picked first: %v", f.q.Kinds())
	}
	if err := f.svc.ReviewBest(ctx, f.user.ID); err != nil {
		t.Fatal(err.Message)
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
	f.svc.plans = plantest.With(f.tx, plantest.Only(featureenum.AI_REVIEWS, 1))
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

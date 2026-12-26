package matching

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
)

// javaUser has two resumes that both list Java; only one is aimed at Java work.
func javaUser() *UserData {
	u := user()
	u.Resumes = []UsableResume{
		{
			Resume: entity.Resume{BaseModel: entity.BaseModel{ID: "BD"}, Name: "ResumeBD", RoleTags: pq.StringArray{"Backend"}, IsDefault: true},
			Skills: []string{"Go", "Java", "Spring Boot", "Kafka", "PostgreSQL"}, VersionId: "V1",
			FocusRole: "Go backend developer", FocusStack: []string{"Go", "PostgreSQL", "Docker", "Kafka", "Redis", "Java"},
		},
		{
			Resume: entity.Resume{BaseModel: entity.BaseModel{ID: "JAVA"}, Name: "resumeJava", RoleTags: pq.StringArray{"Backend"}},
			Skills: []string{"Java", "Spring Boot", "Kafka", "Hibernate"}, VersionId: "V2",
			FocusRole: "Java backend developer", FocusStack: []string{"Java", "Spring Boot", "Hibernate", "Kafka"},
		},
	}
	return u
}

func javaJob() *Candidate {
	c := candidate()
	c.Job.Title = "Java Developer (Backend)"
	c.Analysis.MustHaveSkills = pq.StringArray{"Java", "Spring Boot", "Kafka"}
	c.Analysis.NiceToHaveSkills = pq.StringArray{"AWS"}
	return c
}

func pickEval(c *Candidate, p entity.SearchProfile, u *UserData) Outcome {
	return Evaluator{TieMargin: 5, SimilarityFloor: 0.4, UsdToInr: 85, FocusPoints: 15, PickMargin: 10, PickMax: 4}.Evaluate(c, p, u, now)
}

func TestFocusFit(t *testing.T) {
	analysis := entity.JDAnalysis{MustHaveSkills: pq.StringArray{"Java", "Spring Boot", "Kafka"}}

	javaFit, shared := FocusFit("Java Developer", analysis, []string{"Java", "Spring Boot", "Hibernate", "Kafka"})
	goFit, _ := FocusFit("Java Developer", analysis, []string{"Go", "PostgreSQL", "Docker", "Kafka", "Redis", "Java"})
	if javaFit <= goFit || javaFit < 0.9 {
		t.Errorf("java resume fit %.2f should clearly beat the go resume's %.2f", javaFit, goFit)
	}
	if strings.Join(shared, ",") != "Java,Spring Boot,Kafka" {
		t.Errorf("shared = %v", shared)
	}

	if fit, _ := FocusFit("Java Developer", analysis, nil); fit != 0 {
		t.Errorf("no focus should fit 0, got %v", fit)
	}
}

func TestJavaJobPicksTheJavaResume(t *testing.T) {
	p := profile()
	p.TargetRoles = pq.StringArray{"Java Developer"}

	out := pickEval(javaJob(), p, javaUser())
	if !out.Passed || out.Resume.Resume.ID != "JAVA" {
		t.Fatalf("picked %v, want resumeJava (outcome %+v)", out.Resume, out)
	}
	if !strings.HasPrefix(out.ResumeReason, "resumeJava: Java backend developer; its main stack has Java") || out.ResumePick != resumepickenum.SCORE {
		t.Errorf("reason = %q, pick %s", out.ResumeReason, out.ResumePick)
	}
	if len(out.Choices) != 2 {
		t.Errorf("choices = %d", len(out.Choices))
	}
}

func TestUnconfirmedSkillsCount(t *testing.T) {
	u := user()
	// confirmed skills empty: the skills read from the resume are used
	u.Resumes[0].Resume.Skills = nil
	u.Resumes[0].Skills = []string{"Go", "Kafka", "PostgreSQL"}

	out := pickEval(candidate(), profile(), u)
	if !out.Passed || out.Resume.Resume.ID != "R1" || out.Score.MustMatched != 3 {
		t.Fatalf("outcome = %+v", out)
	}
}

// fakeAnalyzer picks a fixed resume, or fails.
type fakeAnalyzer struct {
	pick  int
	err   error
	calls int
	seen  []llm.ResumeOption
}

func (f *fakeAnalyzer) ReviewFit(context.Context, string, string, string, string) (llm.FitReview, error) {
	return llm.FitReview{}, llm.ErrNotConfigured
}

func (f *fakeAnalyzer) HasLLM() bool   { return true }
func (f *fakeAnalyzer) CanEmbed() bool { return false }
func (f *fakeAnalyzer) AnalyzeJD(context.Context, string, string) (llm.JDAnalysis, error) {
	return llm.JDAnalysis{}, errors.New("not used")
}

func (f *fakeAnalyzer) Embed(context.Context, string) ([]float32, error) {
	return nil, llm.ErrNotConfigured
}

func (f *fakeAnalyzer) PickResume(_ context.Context, _ string, options []llm.ResumeOption) (int, string, error) {
	f.calls++
	f.seen = options
	return f.pick, "the job's main stack", f.err
}

func TestCloseCallGoesToTheAI(t *testing.T) {
	// two resumes for the same kind of work: within the pick margin
	c := candidate()
	u := javaUser()
	u.Resumes[1].FocusStack = []string{"Go", "Kafka", "PostgreSQL"}
	u.Resumes[1].Skills = []string{"Go", "Kafka", "PostgreSQL"}
	u.Resumes[0].Skills = []string{"Go", "Kafka", "PostgreSQL"}
	u.Resumes[0].FocusStack = []string{"Go", "Kafka", "PostgreSQL"}

	out := pickEval(c, profile(), u)
	if len(out.Close) != 2 {
		t.Fatalf("close = %d, want a close call", len(out.Close))
	}

	ai := &fakeAnalyzer{pick: 1}
	s := &matchingService{analyzer: ai}
	s.settleResume(context.Background(), c, &out, entity.UserJobMatch{}, false, 0)
	if ai.calls != 1 || out.Resume.Resume.ID != out.Close[1].Resume.Resume.ID || out.ResumePick != resumepickenum.AI ||
		!strings.HasSuffix(out.ResumeReason, ": the job's main stack") {
		t.Fatalf("after AI pick: resume %s, pick %s, reason %q, calls %d", out.Resume.Resume.ID, out.ResumePick, out.ResumeReason, ai.calls)
	}
	if ai.seen[0].Role == "" || len(ai.seen[0].MainStack) == 0 {
		t.Errorf("the AI should get each resume's focus: %+v", ai.seen)
	}

	// a re-match keeps the earlier AI pick without asking again
	prior := entity.UserJobMatch{ResumeId: out.Resume.Resume.ID, ResumePick: resumepickenum.AI, ResumeReason: &out.ResumeReason}
	again := pickEval(c, profile(), u)
	s.settleResume(context.Background(), c, &again, prior, true, 0)
	if ai.calls != 1 || again.Resume.Resume.ID != prior.ResumeId {
		t.Errorf("re-match asked the AI again (%d calls) or changed the resume to %s", ai.calls, again.Resume.Resume.ID)
	}

	// the AI failing leaves the score's pick
	failing := &fakeAnalyzer{err: errors.New("busy")}
	third := pickEval(c, profile(), u)
	first := third.Resume.Resume.ID
	(&matchingService{analyzer: failing}).settleResume(context.Background(), c, &third, entity.UserJobMatch{}, false, 0)
	if third.Resume.Resume.ID != first || third.ResumePick != resumepickenum.SCORE {
		t.Errorf("a failed AI pick changed the resume: %s, %s", third.Resume.Resume.ID, third.ResumePick)
	}
}

func TestUsersOwnResumeChoiceStays(t *testing.T) {
	c := javaJob()
	p := profile()
	p.TargetRoles = pq.StringArray{"Java Developer"}
	out := pickEval(c, p, javaUser())

	reason := "ResumeBD: chosen by you"
	prior := entity.UserJobMatch{ResumeId: "BD", ResumePick: resumepickenum.USER, ResumeReason: &reason}
	ai := &fakeAnalyzer{}
	(&matchingService{analyzer: ai}).settleResume(context.Background(), c, &out, prior, true, 0)

	if out.Resume.Resume.ID != "BD" || out.ResumePick != resumepickenum.USER || out.ResumeReason != reason || ai.calls != 0 {
		t.Errorf("user's choice: resume %s, pick %s, reason %q, AI calls %d", out.Resume.Resume.ID, out.ResumePick, out.ResumeReason, ai.calls)
	}
}

func TestUsableResumeFallsBackToSuggestedSkills(t *testing.T) {
	role, summary := "Java backend developer", "Java services."
	v := entity.ResumeVersion{
		BaseModel: entity.BaseModel{ID: "V9"}, SuggestedSkills: pq.StringArray{"Java", "Spring Boot"},
		FocusRole: &role, FocusSummary: &summary, FocusStack: pq.StringArray{"Java"},
	}

	u := usableResume(entity.Resume{Name: "resumeJava"}, v)
	if strings.Join(u.Skills, ",") != "Java,Spring Boot" || u.FocusRole != role || u.VersionId != "V9" {
		t.Errorf("unconfirmed resume = %+v", u)
	}

	confirmed := usableResume(entity.Resume{Skills: pq.StringArray{"Go"}, SkillsConfirmedAt: &now}, v)
	if strings.Join(confirmed.Skills, ",") != "Go" {
		t.Errorf("confirmed skills should win, got %v", confirmed.Skills)
	}
}

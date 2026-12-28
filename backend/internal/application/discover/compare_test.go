package discover

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

func bySkill(list []CompareSkill) map[string]CompareSkill {
	out := map[string]CompareSkill{}
	for _, s := range list {
		out[s.Skill] = s
	}

	return out
}

func TestCompareQuotesBothSides(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	me := e.user.ID
	plantest.Give(t, e.tx, me, planenum.PRO_PLUS)
	e.addJob(t, "wide", "Backend Engineer", "Pune, India",
		"You will build event pipelines on Kafka every day. PostgreSQL. Strong Kubernetes knowledge is needed; Message Queues help.", time.Now())

	got, err := e.svc.Compare(ctx, me, e.jobs["wide"].ID, "")
	ok(t, err)
	s := bySkill(got.Skills)
	if k := s["Kafka"]; k.Status != SkillShown || k.JobSays != "You will build event pipelines on Kafka every day." ||
		len(k.Evidence) != 1 || k.Evidence[0].Text != "Built Kafka consumers in Java" || k.Evidence[0].Where != "Backend Developer, Acme" {
		t.Errorf("Kafka: %+v", k)
	}
	if p := s["PostgreSQL"]; p.Status != SkillListed || len(p.Evidence) != 0 { // in the skills list, no line shows it
		t.Errorf("PostgreSQL: %+v", p)
	}
	if k := s["Kubernetes"]; k.Status != SkillMissing || k.Need != NeedMentioned || !strings.HasPrefix(k.JobSays, "Strong Kubernetes") {
		t.Errorf("Kubernetes: %+v", k)
	}
	if m := s["Message Queues"]; m.Status != SkillShown || m.Evidence[0].Through != "Kafka" {
		t.Errorf("Message Queues: %+v", m)
	}
	if len(got.Checks) != 2 || len(got.Resumes) != 1 || got.Resumes[0].Has != 3 || got.Resumes[0].Total != len(got.Skills) {
		t.Errorf("checks %+v, resumes %+v", got.Checks, got.Resumes)
	}

	// the AI's reading says which are must-haves; they come first
	must(t, e.tx.Create(&entity.JDAnalysis{
		JdHash: e.jobs["wide"].JdHash, RoleCategory: "BACKEND", Seniority: "MID", Provider: "fake", Model: "fake",
		MustHaveSkills: pq.StringArray{"Kubernetes", "kafka"}, NiceToHaveSkills: pq.StringArray{"Kafka", "Postgres"},
	}).Error)
	got, err = e.svc.Compare(ctx, me, e.jobs["wide"].ID, "")
	ok(t, err)
	order := []string{}
	for _, sk := range got.Skills {
		order = append(order, sk.Skill+" "+sk.Need)
	}
	if strings.Join(order, ", ") != "Kubernetes MUST, Kafka MUST, PostgreSQL NICE" {
		t.Errorf("order %v", order)
	}
}

func TestCompareIsForProPlusAndOwnResumes(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	me, good := e.user.ID, e.jobs["good"].ID
	refused := func(name string, code int, userId, resumeId string) {
		t.Helper()
		if _, err := e.svc.Compare(ctx, userId, good, resumeId); err == nil || err.Code != code {
			t.Errorf("%s: %v", name, err)
		}
	}
	refused("on Pro", httperror.PAYMENT_REQUIRED, me, "")
	plantest.Give(t, e.tx, me, planenum.PRO_PLUS)
	plantest.Give(t, e.tx, e.other.ID, planenum.PRO_PLUS)
	mine, err := e.svc.Compare(ctx, me, good, "")
	ok(t, err)
	refused("without a resume", httperror.CONFLICT, e.other.ID, "")
	refused("with another user's resume", httperror.CONFLICT, e.other.ID, mine.ResumeId)
	refused("with an unknown resume", httperror.NOT_FOUND, me, "nope")
	must(t, e.tx.Model(&entity.ResumeVersion{}).Where("user_id = ?", me).Update("structured", nil).Error)
	refused("before the resume is read", httperror.CONFLICT, me, "")
}

func TestClipAroundKeepsTheSkill(t *testing.T) {
	long := strings.Repeat("é word ", 80) + "Kafka " + strings.Repeat("more ", 80)
	got := clipAround(long, "Kafka")
	if !strings.Contains(got, "Kafka") || !utf8.ValidString(got) || utf8.RuneCountInString(got) > maxQuote+2 {
		t.Errorf("clipped to %q", got)
	}
	if clipAround("short", "Kafka") != "short" {
		t.Error("a short line was changed")
	}
}

func TestASentenceIsBetterProofThanAListOfTools(t *testing.T) {
	r := readResume{lines: linesOf(resumedoc.Doc{Projects: []resumedoc.Project{
		{Name: "Ledger", Tech: []string{"Java", "SQLite"}}, {Name: "Shop", Tech: []string{" "}, Bullets: []string{"Built it on Spring Boot"}},
	}})}
	s := bySkill(r.compare([]CompareSkill{{Skill: "Java"}, {Skill: "SQLite"}}))
	if e := s["Java"].Evidence; len(e) != 1 || e[0].Through != "Spring Boot" {
		t.Errorf("Java: %+v", e)
	}
	if e := s["SQLite"].Evidence; len(e) != 1 || e[0].Text != "Java, SQLite" {
		t.Errorf("SQLite: %+v", e)
	}
}

func TestSummaryAndSkillsAreNotProof(t *testing.T) {
	r := readResume{person: person{have: map[string]bool{}}, lines: linesOf(resumedoc.Doc{
		Summary: "Engineer who likes Docker", Skills: []string{"Redis"},
		Projects: []resumedoc.Project{{Name: "Shop", Tech: []string{"React", "Go"}}},
	})}
	s := bySkill(r.compare([]CompareSkill{{Skill: "Docker"}, {Skill: "Redis"}, {Skill: "Go"}, {Skill: "Rust"}}))
	if s["Docker"].Status != SkillListed || s["Redis"].Status != SkillListed || s["Go"].Status != SkillShown ||
		s["Go"].Evidence[0].Where != "Project, Shop" || s["Rust"].Status != SkillMissing {
		t.Errorf("%+v", s)
	}
}

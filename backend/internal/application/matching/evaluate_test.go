package matching

import (
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
)

var now = time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func profile() entity.SearchProfile {
	return entity.SearchProfile{
		JobCategories: pq.StringArray{"BACKEND"},
		TargetRoles:   pq.StringArray{"SDE-1", "Backend Engineer", "Software Engineer"}, ExcludedTitleWords: pq.StringArray{"Senior", "Lead", "Intern"},
		MinCtcLpa: 18, UnknownSalaryRule: unknownsalaryenum.REVIEW, ExperienceMinYears: 0, ExperienceMaxYears: 3,
		Places: pq.StringArray{"CITY:bengaluru", "REMOTE_INDIA"}, WorkModes: pq.StringArray{"ONSITE", "HYBRID", "REMOTE"},
		FreshnessDays: 7, MinMatchScore: 60, WeightRole: 30, WeightMustHave: 40, WeightNiceToHave: 15, WeightSimilarity: 15,
	}
}

func candidate() *Candidate {
	posted := now.Add(-48 * time.Hour)
	return &Candidate{
		Job: entity.Job{
			Title: "Software Engineer - Backend", Locations: pq.StringArray{"Bangalore, India"}, PostedAt: &posted,
			DedupHash: "d1", JdText: "We use Go, Kafka and PostgreSQL.",
		},
		Company:  entity.Company{BaseModel: entity.BaseModel{ID: "C1"}, Name: "Acme"},
		Analysis: &entity.JDAnalysis{RoleCategory: "BACKEND", MustHaveSkills: pq.StringArray{"Go", "Kafka", "PostgreSQL"}, NiceToHaveSkills: pq.StringArray{"Kubernetes"}, Seniority: "MID"},
	}
}

func user() *UserData {
	return &UserData{
		Resumes: []UsableResume{
			{Resume: entity.Resume{BaseModel: entity.BaseModel{ID: "R1"}, Name: "Backend", RoleTags: pq.StringArray{"Backend"}, Skills: pq.StringArray{"golang", "Kafka", "Docker"}, IsDefault: true}, VersionId: "V1"},
			{Resume: entity.Resume{BaseModel: entity.BaseModel{ID: "R2"}, Name: "Frontend", RoleTags: pq.StringArray{"Frontend"}, Skills: pq.StringArray{"React", "TypeScript"}}, VersionId: "V2"},
		},
		SeenDedup: map[string]bool{}, CompanyApplied: map[string]int{}, PerCompanyLimit: 5,
		Bands: map[string]map[string]entity.SalaryBand{"C1": {"SDE-2": {MinLpa: 20, MaxLpa: 28}}},
	}
}

func eval(c *Candidate, p entity.SearchProfile, u *UserData) Outcome {
	return Evaluator{TieMargin: 5, SimilarityFloor: 0.4, UsdToInr: 85}.Evaluate(c, p, u, now)
}

func TestHappyPathPicksBestResume(t *testing.T) {
	out := eval(candidate(), profile(), user())

	if !out.Passed || out.Resume.Resume.ID != "R1" || out.Tier != 4 {
		t.Fatalf("outcome = %+v", out)
	}
	if out.Ctc.Source != ctcsourceenum.BAND || *out.Ctc.EstimateLpa != 20 || out.Ctc.Level != "SDE-2" {
		t.Errorf("ctc = %+v", out.Ctc)
	}
	if out.Score.MustMatched != 2 || out.Score.MustTotal != 3 || out.Score.SimilarityUsed {
		t.Errorf("score = %+v", out.Score)
	}
	// role 30*1 + must 40*2/3 + nice 15*0 over 85 (no embeddings) = 66.7
	if out.Score.Total != 66.7 {
		t.Errorf("total = %v", out.Score.Total)
	}
	if got := out.Score.Reason(); got != "Has 2 of 3 must-have skills; missing PostgreSQL" {
		t.Errorf("reason = %q", got)
	}
}

func TestEachStageRejects(t *testing.T) {
	cases := []struct {
		name   string
		change func(c *Candidate, p *entity.SearchProfile, u *UserData)
		stage  skipstageenum.SkipStage
		reason string
	}{
		{"dedup seen", func(c *Candidate, _ *entity.SearchProfile, u *UserData) { u.SeenDedup["d1"] = true }, skipstageenum.DEDUP, "already matched"},
		{"company monthly limit", func(_ *Candidate, _ *entity.SearchProfile, u *UserData) { u.CompanyApplied["C1"] = 5 }, skipstageenum.DEDUP, "limit 5"},
		{"stale", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) {
			c.Job.PostedAt = ptr(now.Add(-12 * 24 * time.Hour))
		}, skipstageenum.FRESHNESS, "posted 12 days ago (limit 7)"},
		{"excluded word", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) { c.Job.Title = "Senior Software Engineer" }, skipstageenum.TITLE, `title contains "Senior"`},
		{"excluded word outside the matching role", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Job.Title, p.TargetRoles, p.ExcludedTitleWords = "Staff Software Engineer", pq.StringArray{"Software Engineer", "Member of Technical Staff"}, pq.StringArray{"Staff"}
		}, skipstageenum.TITLE, `title contains "Staff"`},
		{"wrong role", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) { c.Job.Title = "Account Executive" }, skipstageenum.TITLE, "not a kind you picked"},
		{"senior title for a junior search", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Job.Title, p.ExcludedTitleWords = "Senior Software Engineer", nil
		}, skipstageenum.TITLE, "a senior title"},
		{"wrong city", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) { c.Job.Locations = pq.StringArray{"Mumbai"} }, skipstageenum.LOCATION, "Mumbai"},
		{"remote abroad", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) {
			c.Job.Locations, c.Job.WorkMode = pq.StringArray{"Remote - US"}, ptr("REMOTE")
		}, skipstageenum.LOCATION, "Remote - US"},
		{"work mode", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Job.WorkMode, p.WorkModes = ptr("ONSITE"), pq.StringArray{"REMOTE"}
		}, skipstageenum.LOCATION, "work mode ONSITE"},
		{"too senior", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) { c.Analysis.ExperienceMinYears = ptr(5) }, skipstageenum.EXPERIENCE, "needs 5+ years"},
		{"blocked", func(_ *Candidate, p *entity.SearchProfile, _ *UserData) { p.BlockedCompanyIds = pq.StringArray{"C1"} }, skipstageenum.COMPANY, "blocklist"},
		{"type", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Company.CompanyType, p.CompanyTypes = ptr("SERVICE"), pq.StringArray{"PRODUCT"}
		}, skipstageenum.COMPANY, "SERVICE"},
		{"band low", func(_ *Candidate, p *entity.SearchProfile, _ *UserData) { p.MinCtcLpa = 25 }, skipstageenum.CTC, "below your 25.0"},
		{"listed low", func(c *Candidate, _ *entity.SearchProfile, _ *UserData) {
			c.Job.SalaryMin, c.Job.SalaryMax, c.Job.SalaryCurrency, c.Job.SalaryPeriod = ptr(1000000.0), ptr(1500000.0), ptr("INR"), ptr("1 YEAR")
		}, skipstageenum.CTC, "up to 15.0 LPA"},
		{"unknown salary skip", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Company.ID, p.UnknownSalaryRule = "C9", unknownsalaryenum.SKIP
		}, skipstageenum.CTC, "your rule: skip"},
		{"required skill", func(_ *Candidate, p *entity.SearchProfile, _ *UserData) { p.RequiredSkills = pq.StringArray{"Java"} }, skipstageenum.SKILLS, "(Java)"},
		{"only excluded", func(c *Candidate, p *entity.SearchProfile, _ *UserData) {
			c.Analysis.MustHaveSkills, p.ExcludedSkills = pq.StringArray{"PHP"}, pq.StringArray{"PHP"}
		}, skipstageenum.SKILLS, "only excluded"},
		{"no resume", func(_ *Candidate, _ *entity.SearchProfile, u *UserData) { u.Resumes = nil }, skipstageenum.SCORE, "no confirmed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, p, u := candidate(), profile(), user()
			tc.change(c, &p, u)

			out := eval(c, p, u)
			if out.Passed || out.Stage != tc.stage || !strings.Contains(out.Reason, tc.reason) {
				t.Errorf("got stage=%s reason=%q, want %s containing %q", out.Stage, out.Reason, tc.stage, tc.reason)
			}
		})
	}
}

func TestRulesThatPass(t *testing.T) {
	c, p, u := candidate(), profile(), user()
	c.Job.Title, p.TargetRoles, p.ExcludedTitleWords = "Member of Technical Staff", pq.StringArray{"Member of Technical Staff"}, pq.StringArray{"Staff"}
	if out := eval(c, p, u); out.Stage == skipstageenum.TITLE {
		t.Errorf("an excluded word inside the target role that matched should not exclude the title: %+v", out)
	}

	c, p, u = candidate(), profile(), user()
	c.Job.Locations, c.Job.WorkMode = pq.StringArray{"Remote - India"}, ptr("REMOTE")
	if out := eval(c, p, u); !out.Passed {
		t.Errorf("remote India should pass: %+v", out)
	}

	c = candidate()
	c.Company.ID = "C9" // no band, unknown salary → REVIEW rule
	out := eval(c, p, u)
	if !out.Passed || !out.Ctc.ForceReview || out.Ctc.Source != ctcsourceenum.UNKNOWN {
		t.Errorf("unknown salary with REVIEW rule = %+v", out)
	}

	c = candidate()
	c.Job.SalaryMin, c.Job.SalaryMax, c.Job.SalaryCurrency, c.Job.SalaryPeriod = ptr(30000.0), ptr(40000.0), ptr("USD"), ptr("1 YEAR")
	out = eval(c, p, u)
	if !out.Passed || out.Ctc.Source != ctcsourceenum.LISTED || *out.Ctc.EstimateLpa != 34 {
		t.Errorf("USD listed salary = %+v", out.Ctc)
	}

	c = candidate()
	c.Analysis = nil
	if out := eval(c, p, u); out.Passed || !out.NeedsAnalysis {
		t.Errorf("without analysis the cheap stages pass and analysis is requested: %+v", out)
	}

	p.Tier1CompanyIds = pq.StringArray{"C1"}
	if out := eval(candidate(), p, u); out.Tier != 1 {
		t.Errorf("tier = %d", out.Tier)
	}
}

func TestTieGoesToDefault(t *testing.T) {
	u := user()
	u.Resumes[0].Resume.IsDefault = false
	u.Resumes[1] = UsableResume{Resume: entity.Resume{
		BaseModel: entity.BaseModel{ID: "R3"}, Name: "Backend 2", RoleTags: pq.StringArray{"Backend"},
		Skills: pq.StringArray{"Go", "Kafka"}, IsDefault: true,
	}, VersionId: "V3"}

	out := eval(candidate(), profile(), u)
	if !out.Passed || out.Resume.Resume.ID != "R3" {
		t.Errorf("equal scores: the default resume should win, got %s", out.Resume.Resume.ID)
	}
}

func TestSimilarityAndLevels(t *testing.T) {
	a := entity.JDAnalysis{RoleCategory: "BACKEND", MustHaveSkills: pq.StringArray{"Go"}}
	w := Weights{Role: 30, MustHave: 40, NiceToHave: 15, Similarity: 15}

	same := ScoreResume(TagCategories([]string{"Backend"}), []string{"Go"}, []float32{1, 0}, a, []float32{1, 0}, w, 0.4)
	if !same.SimilarityUsed || same.Similarity != 1 || same.Total != 92.5 {
		t.Errorf("identical embeddings = %+v", same)
	}

	far := ScoreResume(TagCategories([]string{"Backend"}), []string{"Go"}, []float32{1, 0}, a, []float32{0, 1}, w, 0.4)
	if far.Similarity != 0 {
		t.Errorf("orthogonal embeddings = %+v", far)
	}

	levels := map[string]string{
		"Software Engineer II": LevelSDE2, "SDE-1 Backend": LevelSDE1, "Senior Engineer": LevelSenior,
		"Staff Engineer": LevelStaff, "Associate Software Engineer": LevelSDE1,
	}
	for title, want := range levels {
		if got := LevelFor(title, nil, nil); got != want {
			t.Errorf("LevelFor(%q) = %s, want %s", title, got, want)
		}
	}
	if LevelFor("Software Engineer", &entity.JDAnalysis{Seniority: "SENIOR"}, nil) != LevelSenior {
		t.Error("seniority from analysis")
	}
	if LevelFor("Software Engineer", nil, ptr(1)) != LevelSDE1 {
		t.Error("level from years")
	}
}

func TestTitleMatching(t *testing.T) {
	cases := []struct {
		title, role string
		want        bool
	}{
		{"SDE 1 - Payments", "SDE-1", true},
		{"Software Engineer II, Backend", "Software Engineer", true},
		{"Backend Software Engineer", "Backend Engineer", true},
		{"Engineering Manager", "Software Engineer", false},
		// synonyms: an SDE is a software development engineer
		{"Software Development Engineer", "SDE-1", true},
	}

	for _, tc := range cases {
		if got := jobtitle.Matches(tc.title, tc.role); got != tc.want {
			t.Errorf("Matches(%q, %q) = %v", tc.title, tc.role, got)
		}
	}
}

func TestJobCategoryMustBeOneTheSearchAsksFor(t *testing.T) {
	for _, c := range []struct {
		job    string
		wanted []string
		passes bool
	}{
		{"BACKEND", []string{"BACKEND"}, true},
		{"SALES", []string{"BACKEND"}, false},
		{"BACKEND", []string{"FULL_STACK"}, true}, // full stack sits next to backend and frontend
		{"FULL_STACK", []string{"FRONTEND"}, true},
		{"MOBILE", []string{"FULL_STACK"}, false},
		{"HARDWARE", []string{"EMBEDDED"}, true}, // related pairs pass both ways
		{"EMBEDDED", []string{"HARDWARE"}, true},
		{"SOLUTIONS", []string{"SALES"}, true},
		{"MARKETING", []string{"CONTENT"}, true},
		{"MANUFACTURING", []string{"MECHANICAL"}, true},
		{"CIVIL", []string{"MECHANICAL"}, false},
		{"HEALTHCARE", []string{"PHARMA"}, false},
	} {
		cand, p := candidate(), profile()
		cand.Analysis.RoleCategory, p.JobCategories = c.job, c.wanted

		out := eval(cand, p, user())
		if c.passes == (out.Stage == skipstageenum.CATEGORY) {
			t.Errorf("%s job for %v: stage %s %q", c.job, c.wanted, out.Stage, out.Reason)
		}
	}
}

// a job the reader couldn't place needs a title that says it is the user's kind of work
func TestAnUnplacedJobNeedsATitleOfTheKind(t *testing.T) {
	for title, passes := range map[string]bool{
		"Software Development Engineer II, AB ESI":                true,
		"Software Development Engineer II, EU INTech PGX":         true,
		"Software Development Engg II, Project Tez":               true,
		"Golang Developer":                                        true,
		"Rigging Artist":                                          false,
		"Audio Data Annotators":                                   false,
		"Vigilance- Forensic Investigation":                       false,
		"SaaS Co-Founder / CMO (100 % remote) (m/f/d)":            false,
		"Applied AI Co-Founder / CPTO (100 % remote) (m/f/d)":     false,
		"Talent Network - General Application (BrandStory Group)": false,
		"Don't see a fit? Fill out a general application!":        false,
		"Coder - Professional (Bhatti GI)":                        false,
		"System Engineering I":                                    false,
	} {
		cand, p := candidate(), profile()
		cand.Job.Title, cand.Analysis.RoleCategory = title, "OTHER"
		p.JobCategories, p.TargetRoles = []string{"BACKEND", "FULL_STACK"}, []string{"Software Engineer", "SDE-2", "Golang Developer"}
		if reason := checkCategory(cand, p); passes != (reason == "") {
			t.Errorf("%q: %q", title, reason)
		}
	}
	// any kind of work, not just software
	cand, p := candidate(), profile()
	cand.Job.Title, cand.Analysis.RoleCategory, p.JobCategories, p.TargetRoles = "Finance Executive", "OTHER", []string{"FINANCE"}, nil
	if reason := checkCategory(cand, p); reason != "" {
		t.Errorf("finance: %q", reason)
	}
}

func TestCategorySkipReasonNamesBothSides(t *testing.T) {
	cand, p := candidate(), profile()
	cand.Analysis.RoleCategory, p.JobCategories = "CIVIL", pq.StringArray{"BACKEND", "FIELD_SERVICE"}

	out := eval(cand, p, user())
	if want := "this is a civil & construction job; your categories are backend, field service & technician"; out.Reason != want {
		t.Errorf("reason = %q, want %q", out.Reason, want)
	}
}

func TestEveryCategoryHasASkipReasonName(t *testing.T) {
	for _, c := range llm.RoleCategories {
		if _, ok := categoryLabels[c]; !ok && c != llm.RoleOther {
			t.Errorf("category %s has no name for skip reasons", c)
		}
	}
}

func TestRelatedCategoriesScoreAsAdjacent(t *testing.T) {
	for _, c := range []struct {
		resume map[string]bool
		job    string
		want   float64
	}{
		{map[string]bool{"EMBEDDED": true}, "EMBEDDED", 1},
		{map[string]bool{"EMBEDDED": true}, "HARDWARE", adjacentRole},
		{map[string]bool{"SALES": true}, "SOLUTIONS", adjacentRole},
		{map[string]bool{"BACKEND": true}, "FULL_STACK", adjacentRole},
		{map[string]bool{"FULL_STACK": true}, "FRONTEND", adjacentRole},
		{map[string]bool{"CIVIL": true}, "MECHANICAL", 0},
	} {
		if got := roleScore(c.resume, c.job); got != c.want {
			t.Errorf("resume %v, job %s: role score %v, want %v", c.resume, c.job, got, c.want)
		}
	}
}

func TestResumeTagsNameNewCategories(t *testing.T) {
	got := TagCategories([]string{"Embedded Firmware", "Civil Site Engineer", "Content Writer"})
	for _, c := range []string{"EMBEDDED", "CIVIL", "CONTENT"} {
		if !got[c] {
			t.Errorf("tags should name %s, got %v", c, got)
		}
	}
}

func TestFinanceSearchMatchesFinanceJobs(t *testing.T) {
	p := profile()
	p.JobCategories = pq.StringArray{"FINANCE"}
	p.TargetRoles = pq.StringArray{"Accountant", "Finance Executive"}

	cand := candidate()
	cand.Job.Title = "Accountant"
	cand.Job.JdText = "Requirements: Tally, GST and TDS filing, bank reconciliation, Excel."
	cand.Analysis = &entity.JDAnalysis{
		RoleCategory: "FINANCE", MustHaveSkills: pq.StringArray{"Tally", "GST", "TDS", "Reconciliation"},
		NiceToHaveSkills: pq.StringArray{"Excel"}, Seniority: "JUNIOR",
	}

	u := user()
	// an untagged resume is for the work the AI read it as
	u.Resumes = []UsableResume{{Resume: entity.Resume{
		BaseModel: entity.BaseModel{ID: "R3"}, Name: "Finance", IsDefault: true,
		Skills: pq.StringArray{"tally prime", "GST", "TDS", "bank reconciliation", "MS Excel"},
	}, VersionId: "V3", FocusRole: "Accountant (GST, Tally)"}}

	out := eval(cand, p, u)
	if !out.Passed || out.Score.Role != 1 || out.Score.MustMatched != 4 {
		t.Fatalf("outcome = %+v, score %+v", out, out.Score)
	}
}

func TestTitleSkipsBecomeCountsWithAFewExamples(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 4, 0, 0, time.UTC)
	skips := []entity.SkippedJob{
		{UserId: "u", JobId: "1", SearchProfileId: "p", Stage: "TITLE", Reason: `title contains "Senior"`},
		{UserId: "u", JobId: "2", SearchProfileId: "p", Stage: "TITLE", Reason: `title contains "Senior"`},
		{UserId: "u", JobId: "3", SearchProfileId: "p", Stage: "EXPERIENCE", Reason: "needs 5+ years"},
		{UserId: "u", JobId: "4", SearchProfileId: "p", Stage: "TITLE", Reason: "title does not match your target roles"},
	}

	kept, counts := splitTitleSkips(skips, 1, now)

	if len(kept) != 2 || kept[0].JobId != "1" || kept[1].JobId != "3" {
		t.Errorf("kept = %+v; want the first title example and every other skip", kept)
	}
	if len(counts) != 2 || counts[0].Jobs != 2 || counts[1].Jobs != 1 || !counts[0].Day.Equal(time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("counts = %+v; want per reason, per day", counts)
	}
}

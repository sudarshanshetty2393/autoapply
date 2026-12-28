package matching

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type fixture struct {
	svc     *matchingService
	tx      *gorm.DB
	q       *queue.RecordingQueue
	user    entity.User
	company entity.Company
	profile entity.SearchProfile
	jobs    map[string]entity.Job
}

func setup(t *testing.T, mode applymodeenum.ApplyMode) *fixture {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	f := &fixture{tx: tx, q: &queue.RecordingQueue{}, user: testutil.CreateUser(t, tx, "matcher@example.test"), jobs: map[string]entity.Job{}}

	router := llm.NewRouter(nil, nil, nil, 25, time.Minute) // keyword analysis only
	f.svc = NewMatchingService(repo, f.q, router, nil, plantest.New(tx), Settings{
		FirstReviews: 10,
		BotEnabled:   true, TitleSkipSamples: 50, TieMargin: 5, SimilarityFloor: 0.4, UsdToInr: 85, CompanyCooldown: 30 * 24 * time.Hour, JobsPerBatch: 50,
		RematchLookback: 30 * 24 * time.Hour, MatchMaxAttempts: 3, AnalyzeMaxAttempts: 3, DefaultCompanyCap: 5,
	}).(*matchingService)

	plantest.Give(t, tx, f.user.ID, planenum.PRO)
	token := "matchco"
	f.company = entity.Company{
		Name: "MatchCo Test", Slug: "matchco-test-" + entity.NewID(), CareersURL: "https://x", ATS: atsenum.GREENHOUSE,
		BoardToken: &token, IsActive: true, CrawlStatus: crawlstatusenum.OK,
	}
	must(t, tx.Create(&f.company).Error)

	version := entity.ResumeVersion{
		ResumeId: "", UserId: f.user.ID, VersionNo: 1, StorageKey: "k-" + entity.NewID(), FileName: "a.pdf",
		ContentType: "application/pdf", Sha256: strings.Repeat("a", 64), Status: "CONFIRMED", ExtractionStatus: "DONE",
	}
	resume := entity.Resume{
		UserId: f.user.ID, Name: "Backend", RoleTags: pq.StringArray{"Backend"}, Skills: pq.StringArray{"Go", "Kafka", "PostgreSQL"},
		IsDefault: true, IsActive: true, State: resumestateenum.CONFIRMED,
	}
	must(t, tx.Create(&resume).Error)
	version.ResumeId = resume.ID
	must(t, tx.Create(&version).Error)
	must(t, tx.Model(&resume).Update("current_version_id", version.ID).Error)

	f.profile = entity.SearchProfile{
		UserId: f.user.ID, Name: "Backend", IsEnabled: true, TargetRoles: pq.StringArray{"Backend Engineer", "Software Engineer"},
		ExcludedTitleWords: pq.StringArray{"Senior"}, MinCtcLpa: 18, UnknownSalaryRule: unknownsalaryenum.REVIEW, ExperienceMaxYears: 3,
		Places: pq.StringArray{"CITY:bengaluru"}, WorkModes: pq.StringArray{"ONSITE", "HYBRID", "REMOTE"}, FreshnessDays: 7,
		ApplyMode: mode, AutoApplyMinScore: 80, MinMatchScore: 50, WeightRole: 30, WeightMustHave: 40, WeightNiceToHave: 15, WeightSimilarity: 15,
	}
	must(t, tx.Create(&f.profile).Error)

	// the good job asks for 1-3 years, so it is an SDE-1 role
	must(t, tx.Create(&entity.SalaryBand{CompanyId: f.company.ID, Level: "SDE-1", MinLpa: 22, MaxLpa: 30, Source: "ESTIMATE"}).Error)

	f.addJob(t, "good", "Backend Engineer", "Bengaluru", "Requirements\n• 1-3 years of experience\n• Go, Kafka, PostgreSQL\nNice to have\n• Kubernetes")
	f.addJob(t, "senior", "Senior Backend Engineer", "Bengaluru", "Go")
	f.addJob(t, "mumbai", "Backend Engineer", "Mumbai", "Go")
	f.addJob(t, "java", "Software Engineer", "Bengaluru", "Requirements\n• Java, Spring Boot, Hibernate, Oracle Database")

	return f
}

func (f *fixture) addJob(t *testing.T, key, title, location, jd string) {
	t.Helper()

	posted := time.Now().Add(-24 * time.Hour)
	job := entity.Job{
		CompanyId: f.company.ID, Source: atsenum.GREENHOUSE, ExternalId: key + entity.NewID(), Title: title,
		Locations: pq.StringArray{location}, PostedAt: &posted, JdText: jd, JdHash: strings.Repeat(key[:1], 64), ApplyURL: "https://x/" + key,
		ATS: atsenum.GREENHOUSE, DedupHash: strings.Repeat(key[:1], 63) + "d", Status: jobstatusenum.OPEN, FirstSeenAt: posted, LastSeenAt: posted,
	}
	must(t, f.tx.Create(&job).Error)
	f.jobs[key] = job
}

func (f *fixture) ids() []string {
	ids := []string{}
	for _, j := range f.jobs {
		ids = append(ids, j.ID)
	}
	return ids
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestMatchFlowWithAnalysis(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := context.Background()

	// first pass: cheap filters only, analysis requested for jobs that pass them
	if err := f.svc.MatchJobs(ctx, f.ids(), f.user.ID); err != nil {
		t.Fatal(err)
	}

	analyses := 0
	for _, k := range f.q.Kinds() {
		if k == queue.KindAnalyzeJob {
			analyses++
		}
	}
	if analyses != 2 {
		t.Errorf("analysis should be requested only for the 2 jobs passing cheap filters, got %d (%v)", analyses, f.q.Kinds())
	}

	skipped, _ := f.svc.ListSkipped(ctx, f.user.ID, ListSkippedRequest{})
	stages := map[string]string{}
	for _, s := range skipped.Skipped {
		stages[s.JobTitle+"|"+s.Reason] = s.Stage
	}
	if len(skipped.Skipped) != 2 || stages[`Senior Backend Engineer|title contains "Senior"`] != "TITLE" {
		t.Errorf("skips = %+v", skipped.Skipped)
	}
	// title skips are counted per reason (the rows above are the few kept as examples)
	if len(skipped.TitleCounts) != 1 || skipped.TitleCounts[0].Reason != `title contains "Senior"` || skipped.TitleCounts[0].Jobs != 1 {
		t.Errorf("title counts = %+v", skipped.TitleCounts)
	}

	// analyse (keyword analyzer), then match again
	for _, key := range []string{"good", "java"} {
		if err := f.svc.AnalyzeJob(ctx, f.jobs[key].ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.svc.MatchJobs(ctx, f.ids(), f.user.ID); err != nil {
		t.Fatal(err)
	}

	matches, err := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{})
	if err != nil || matches.Total != 2 {
		t.Fatalf("matches = %+v %+v", matches, err)
	}
	// a job of the right kind the resume barely fits is a match too, after the closer one, saying what is missing
	if weak := matches.Matches[1]; weak.Job.Title != "Software Engineer" || weak.Score >= 50 || len(weak.MissingSkills) != 4 {
		t.Errorf("weak match = %+v", weak)
	}

	m := matches.Matches[0]
	if m.Job.Title != "Backend Engineer" || m.Status != matchstatusenum.REVIEW || m.Score < 80 ||
		m.CtcEstimateLpa == nil || *m.CtcEstimateLpa != 22 || m.CtcSource != "BAND" || m.Resume.VersionNo != 1 {
		t.Errorf("match = %+v", m)
	}
	if !strings.Contains(m.Reason, "all 3 must-have skills") {
		t.Errorf("reason = %q", m.Reason)
	}

	skipped, _ = f.svc.ListSkipped(ctx, f.user.ID, ListSkippedRequest{Stage: "SCORE"})
	if skipped.Total != 0 {
		t.Errorf("skipped for its score: %+v", skipped)
	}

	detail, err := f.svc.GetMatch(ctx, f.user.ID, m.Id)
	if err != nil || detail.Analysis == nil || detail.Analysis.Provider != llm.ProviderKeyword || detail.ScoreBreakdown["ctcLevel"] != "SDE-1" {
		t.Errorf("detail = %+v %+v", detail, err)
	}

	// approve → QUEUED; Stop cancels it; reject from CANCELLED is refused
	approved, err := f.svc.ApproveMatch(ctx, f.user.ID, m.Id, ApproveRequest{})
	if err != nil || approved.Status != matchstatusenum.QUEUED {
		t.Fatalf("approve = %+v %+v", approved, err)
	}
	if _, err := f.svc.ApproveMatch(ctx, f.user.ID, m.Id, ApproveRequest{}); err == nil {
		t.Error("approving twice must fail")
	}

	// re-matching keeps an approved match approved
	_ = f.svc.MatchJobs(ctx, f.ids(), f.user.ID)
	again, _ := f.svc.GetMatch(ctx, f.user.ID, m.Id)
	if again.Status != matchstatusenum.QUEUED {
		t.Errorf("rematch changed an approved match to %s", again.Status)
	}

	if n, _ := f.svc.CancelQueued(ctx, f.user.ID, nil); n != 1 {
		t.Errorf("cancelled = %d", n)
	}

	// closing the job expires a not-yet-applied match; expired is never changed again
	_ = f.svc.MatchJobs(ctx, f.ids(), f.user.ID)
	if err := f.svc.JobsClosed(ctx, []string{f.jobs["good"].ID}, nil); err != nil {
		t.Fatal(err)
	}
	closed, _ := f.svc.GetMatch(ctx, f.user.ID, m.Id)
	if closed.Status != matchstatusenum.EXPIRED {
		t.Errorf("status after close = %s", closed.Status)
	}
}

func TestAutoModeAndOverrides(t *testing.T) {
	f := setup(t, applymodeenum.FULL_AUTO)
	ctx := context.Background()

	_ = f.svc.AnalyzeJob(ctx, f.jobs["good"].ID)
	_ = f.svc.MatchJobs(ctx, f.ids(), f.user.ID)

	matches, _ := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{Status: "QUEUED"})
	if matches.Total != 1 {
		t.Fatalf("full auto should queue directly: %+v", matches)
	}

	if _, err := f.svc.RejectMatch(ctx, f.user.ID, matches.Matches[0].Id); err != nil {
		t.Fatal(err)
	}

	// a rejected match is locked: re-matching never brings it back
	_ = f.svc.MatchJobs(ctx, f.ids(), f.user.ID)
	after, _ := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{Status: "QUEUED,REVIEW"})
	if after.Total != 0 {
		t.Errorf("rejected job came back: %+v", after)
	}

	// the user's own band beats the shared one: 15 LPA is below the 18 minimum
	if _, err := f.svc.SaveSalaryBand(ctx, f.user.ID, SaveSalaryBandRequest{CompanyId: f.company.ID, Level: "SDE-1", MinLpa: 15, MaxLpa: 20}); err != nil {
		t.Fatal(err)
	}
	bands, _ := f.svc.ListSalaryBands(ctx, f.user.ID, f.company.ID)
	if len(bands) != 2 {
		t.Errorf("bands = %+v", bands)
	}

	_, err := f.svc.SaveSalaryBand(ctx, f.user.ID, SaveSalaryBandRequest{CompanyId: f.company.ID, Level: "SDE-1", MinLpa: 30, MaxLpa: 20})
	if err == nil {
		t.Error("min above max must be refused")
	}

	if _, err := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{Status: "NOPE"}); err == nil {
		t.Error("unknown status filter must be refused")
	}
}

func TestTitleSkipExamplesStayCappedAcrossRuns(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := context.Background()
	f.svc.settings.TitleSkipSamples = 1
	f.addJob(t, "lead", "Senior Lead Backend Engineer", "Bengaluru", "Go")

	// one run per job, like one crawl per company: each run may keep an example, the total stays at the cap
	for _, key := range []string{"senior", "lead"} {
		if err := f.svc.MatchJobs(ctx, []string{f.jobs[key].ID}, f.user.ID); err != nil {
			t.Fatal(err)
		}
	}

	var rows int64
	must(t, f.tx.Model(&entity.SkippedJob{}).Where("user_id = ? AND stage = 'TITLE'", f.user.ID).Count(&rows).Error)
	if rows != 1 {
		t.Errorf("title skip examples = %d, want 1", rows)
	}

	counts, err := f.svc.repo.SkippedJobRepository.Counts(ctx, f.user.ID, f.profile.ID, time.Now().Add(-48*time.Hour), nil)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, c := range counts {
		total += c.Jobs
	}
	if total != 2 {
		t.Errorf("counted title skips = %d, want 2", total)
	}
}

func TestCleanupDropsOnlyUntouchedExpiredMatches(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := context.Background()
	_ = f.svc.AnalyzeJob(ctx, f.jobs["good"].ID)
	_ = f.svc.MatchJobs(ctx, f.ids(), f.user.ID)
	matches, _ := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{Status: "REVIEW"})
	if matches.Total == 0 {
		t.Fatal("nothing matched")
	}
	id := matches.Matches[0].Id
	repo := repository.NewUserJobMatchRepository(f.tx)
	left := func() (n int64) {
		if _, err := repo.DeleteExpired(ctx, time.Now().Add(-14*24*time.Hour), 100, nil); err != nil {
			t.Fatal(err)
		}
		f.tx.Raw("SELECT count(*) FROM user_job_matches WHERE id = ?", id).Scan(&n)
		return n
	}
	set := func(sql string) {
		if err := f.tx.Exec("UPDATE user_job_matches SET "+sql+" WHERE id = ?", id).Error; err != nil {
			t.Fatal(err)
		}
	}
	set("updated_at = now() - interval '30 days'")
	if left() != 1 {
		t.Error("a match still in review was deleted")
	}
	set("status = 'EXPIRED', picked = true")
	if left() != 1 {
		t.Error("a job the user picked was deleted")
	}
	set("picked = false")
	if left() != 0 {
		t.Error("an old expired match nobody touched should go")
	}
}

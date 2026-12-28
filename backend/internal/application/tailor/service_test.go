package tailor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/maintenance"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

type fakeAI struct{ fail bool }

func (f *fakeAI) HasLLM() bool { return true }
func (f *fakeAI) TailorResume(_ context.Context, _ resumedoc.Doc, _ llm.TailorJob) (resumedoc.Rewrite, string, error) {
	if f.fail {
		return resumedoc.Rewrite{}, "", errors.New("busy")
	}
	return resumedoc.Rewrite{
		Summary: "Backend developer building Kafka consumers in Java.",
		Skills:  []string{"Kafka", "Java", "TypeScript"}, // TypeScript is not in the resume
		Bullets: map[string]string{"E1.1": "Built Kafka consumers in Java handling 20,000 events a day"},
	}, "fake", nil
}

type fakeResumes struct{}

func (fakeResumes) Contact(context.Context, string) resumedoc.Contact {
	return resumedoc.Contact{Name: "Arjun Mehta", Email: "arjun@example.test"}
}

type fakePrinter struct{ fail bool }

func (p fakePrinter) PDF(context.Context, []byte) ([]byte, error) {
	if p.fail {
		return nil, errors.New("chrome crashed")
	}
	return []byte("%PDF-1.4 tailored"), nil
}

type env struct {
	tx    *gorm.DB
	svc   *tailorService
	repo  repository.Repository
	store *storagetest.MemoryStorage
	queue *queue.RecordingQueue
	user  entity.User
	other entity.User
	match entity.UserJobMatch
}

func newEnv(t *testing.T) *env {
	t.Helper()
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	e := &env{
		tx: tx, repo: repo, store: storagetest.NewMemoryStorage(), queue: &queue.RecordingQueue{},
		user: testutil.CreateUser(t, tx, "tailor@example.test"), other: testutil.CreateUser(t, tx, "tailor-other@example.test"),
	}
	e.svc = NewTailorService(repo, e.queue, e.store, &fakeAI{}, fakeResumes{}, fakePrinter{},
		plantest.With(tx, plantest.Only(featureenum.TAILORING, 3)), Settings{PrintMaxAttempts: 3}).(*tailorService)
	plantest.Give(t, tx, e.user.ID, planenum.PRO)
	plantest.Give(t, tx, e.other.ID, planenum.PRO)

	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// TypeScript is a confirmed skill the PDF never names: it counts as the resume's
	resume := entity.Resume{
		UserId: e.user.ID, Name: "Backend", State: resumestateenum.CONFIRMED, IsActive: true,
		Skills: pq.StringArray{"Java", "Kafka", "TypeScript"},
	}
	must(tx.Create(&resume).Error)
	text := "Backend Developer Acme Built Kafka consumers in Java, about 20,000 events a day. Java Kafka PostgreSQL"
	version := entity.ResumeVersion{
		ResumeId: resume.ID, UserId: e.user.ID, VersionNo: 1, StorageKey: "k", FileName: "cv.pdf",
		ContentType: "application/pdf", Sha256: strings.Repeat("a", 64), Status: versionstatusenum.CONFIRMED,
		ExtractionStatus: extractionstatusenum.DONE, ExtractedText: &text,
		Structured: entity.JSON[entity.ResumeStructured]{Val: &entity.ResumeStructured{Doc: resumedoc.Doc{
			Skills: []string{"Java", "Kafka", "PostgreSQL"},
			Experience: []resumedoc.Role{{
				Title: "Backend Developer", Company: "Acme", Start: "Jun 2024", End: "Present",
				Bullets: []string{"Worked on Kafka consumers in Java, about 20,000 events a day"},
			}},
		}}},
	}
	must(tx.Create(&version).Error)

	company := entity.Company{
		Name: "Hevo", Slug: "hevo-tailor", CareersURL: "https://example.test/hevo", ATS: atsenum.GREENHOUSE,
		IsActive: true, CrawlStatus: crawlstatusenum.OK,
	}
	must(tx.Create(&company).Error)
	must(tx.Create(&entity.JDAnalysis{
		JdHash: "tailor-jd", RoleCategory: "BACKEND",
		MustHaveSkills: pq.StringArray{"Java", "Kafka", "TypeScript"},
	}).Error)
	job := entity.Job{
		CompanyId: company.ID, Source: atsenum.GREENHOUSE, ExternalId: "t1", Title: "Associate SDE", JdHash: "tailor-jd",
		DedupHash: "tailor-d", Status: jobstatusenum.OPEN, FirstSeenAt: time.Now(),
	}
	must(tx.Create(&job).Error)
	e.match = entity.UserJobMatch{
		UserId: e.user.ID, JobId: job.ID, CompanyId: company.ID, ResumeId: resume.ID,
		ResumeVersionId: version.ID, Status: matchstatusenum.REVIEW, DedupHash: "tailor-d",
	}
	must(tx.Create(&e.match).Error)
	_ = ctx

	return e
}

func (e *env) reload(t *testing.T) entity.UserJobMatch {
	t.Helper()
	m, err := e.repo.UserJobMatchRepository.GetById(context.Background(), e.user.ID, e.match.ID, nil)
	if err != nil || m == nil {
		t.Fatalf("reload: %v", err)
	}
	return *m
}

func TestTailorReviewApprovePrint(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	got, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "PROPOSED" || !strings.Contains(got.HTML, "Built Kafka consumers") || got.TailorsLeft != 2 {
		t.Errorf("tailored = %+v", got)
	}
	// the confirmed skill counts: nothing is missing, and the AI may list it
	if len(got.Missing) != 0 || len(got.NamedAfter) != 3 {
		t.Errorf("named %v, missing %v: TypeScript is a confirmed skill", got.NamedAfter, got.Missing)
	}
	if len(got.Removed) != 0 {
		t.Errorf("removed = %+v", got.Removed)
	}
	if got.Original.Experience[0].Bullets[0] == got.Proposed.Experience[0].Bullets[0] {
		t.Error("the review can't show before and after")
	}

	// the user's edit is kept as written; the AI's proposal stays for "keep the AI's"
	edited := got.Doc
	edited.Experience[0].Bullets[0] = "Designed Kafka consumers in Java, my own words"
	if _, err := e.svc.Preview(ctx, e.user.ID, e.match.ID, EditRequest{Doc: edited, Template: resumedoc.Classic}); err != nil {
		t.Fatal(err)
	}
	// a tab showing an older tailoring can't write over this one
	if _, err := e.svc.Edit(ctx, e.user.ID, e.match.ID, EditRequest{CreatedAt: got.CreatedAt.Add(-time.Hour), Doc: edited}); err == nil ||
		err.Code != httperror.CONFLICT {
		t.Errorf("a stale edit = %v", err)
	}
	saved, err := e.svc.Edit(ctx, e.user.ID, e.match.ID, EditRequest{CreatedAt: got.CreatedAt, Doc: edited, Template: resumedoc.Classic})
	if err != nil || saved.Doc.Experience[0].Bullets[0] != "Designed Kafka consumers in Java, my own words" ||
		saved.Proposed.Experience[0].Bullets[0] == saved.Doc.Experience[0].Bullets[0] || saved.Template != resumedoc.Classic {
		t.Fatalf("edit = %+v, %v", saved.Doc.Experience[0].Bullets, err)
	}

	// a re-score saves the whole match row: the tailored resume survives it
	m := e.reload(t)
	m.Score = 77
	m.Tailored.Val, m.TailoredState = nil, nil // a re-match works on its own copy
	if _, err := e.repo.UserJobMatchRepository.Save(ctx, m, nil); err != nil {
		t.Fatal(err)
	}
	if e.reload(t).Tailored.Val == nil {
		t.Fatal("a re-score wiped the tailored resume")
	}

	// approving queues the match, but nothing applies until the PDF is printed
	if err := e.svc.Approve(ctx, e.user.ID, e.match.ID, ApproveRequest{Template: resumedoc.Classic}); err != nil {
		t.Fatal(err)
	}
	m = e.reload(t)
	if m.Tailored.Val.Doc.Experience[0].Bullets[0] != "Designed Kafka consumers in Java, my own words" {
		t.Error("the approved resume lost the user's edit")
	}
	if m.Status != matchstatusenum.QUEUED || *m.TailoredState != tailorstateenum.PRINTING || m.Tailored.Val.Template != resumedoc.Classic {
		t.Fatalf("after approve: %s %s", m.Status, *m.TailoredState)
	}
	if next, _ := e.repo.UserJobMatchRepository.NextQueued(ctx, e.user.ID, nil, nil, nil); next != nil {
		t.Error("the match was picked for applying before its PDF existed")
	}
	if _, _, ok := m.TailoredFile(); ok {
		t.Error("a tailored resume still printing would be sent")
	}

	job := e.queue.Jobs[len(e.queue.Jobs)-1].(queue.RenderTailoredArgs)
	if err := e.svc.Print(ctx, job.UserId, job.MatchId, false); err != nil {
		t.Fatal(err)
	}
	m = e.reload(t)
	key, name, ok := m.TailoredFile()
	if !ok || !e.store.Has(key) || name != "Arjun-Mehta-Associate-SDE.pdf" {
		t.Fatalf("printed: %q %q %v", key, name, ok)
	}
	file, shown, err := e.svc.File(ctx, e.user.ID, e.match.ID)
	if err != nil || shown != name || file.SizeBytes == 0 {
		t.Errorf("the PDF to view: %q, %d bytes, %v", shown, file.SizeBytes, err)
	}
	if _, _, err := e.svc.File(ctx, e.other.ID, e.match.ID); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("another user opened the PDF: %v", err)
	}
	if next, _ := e.repo.UserJobMatchRepository.NextQueued(ctx, e.user.ID, nil, nil, nil); next == nil || next.ID != e.match.ID {
		t.Error("the printed match isn't picked for applying")
	}

	// only matches waiting for review can be tailored; nobody else's
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err == nil || err.Code != httperror.CONFLICT {
		t.Errorf("tailoring a queued match = %v", err)
	}
	if _, err := e.svc.Get(ctx, e.other.ID, e.match.ID, ""); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("another user read it: %v", err)
	}
}

// A match queued by automatic applying sends the user's own resume, even with a tailored proposal on it.
func TestAutomaticApplyingNeverSendsATailoredResume(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err != nil {
		t.Fatal(err)
	}
	// the apply mode changes to full auto and a re-match queues the match on its own
	if _, err := e.repo.UserJobMatchRepository.UpdateStatus(ctx, e.match.ID, []matchstatusenum.MatchStatus{matchstatusenum.REVIEW},
		matchstatusenum.QUEUED, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := e.reload(t).TailoredFile(); ok {
		t.Fatal("an automatically queued match would send the tailored resume")
	}
	if err := e.svc.Approve(ctx, e.user.ID, e.match.ID, ApproveRequest{}); err == nil {
		t.Error("a match not in review was approved with its tailored resume")
	}
}

func TestPrintFailureSendsTheMatchBackToReview(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.svc.printer = fakePrinter{fail: true}
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Approve(ctx, e.user.ID, e.match.ID, ApproveRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Print(ctx, e.user.ID, e.match.ID, false); err == nil {
		t.Error("a failed print that will be retried returned no error")
	}
	if err := e.svc.Print(ctx, e.user.ID, e.match.ID, true); err != nil {
		t.Fatal(err)
	}
	m := e.reload(t)
	if m.Status != matchstatusenum.REVIEW || *m.TailoredState != tailorstateenum.FAILED {
		t.Errorf("after the final failure: %s %s", m.Status, *m.TailoredState)
	}
}

func TestTailorLimitAndDiscard(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.svc.ai = &fakeAI{fail: true}
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err == nil || err.Code != httperror.SERVICE_UNAVAILABLE {
		t.Errorf("a failed AI call = %v", err)
	}
	e.svc.ai = &fakeAI{}
	for range 6 { // 3 credits, each good for 2 tries on the same job
		if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err != nil {
			t.Fatal(err) // the failed call used nothing
		}
	}
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("a 7th tailoring = %v", err)
	}
	if err := e.svc.Discard(ctx, e.user.ID, e.match.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := e.svc.Get(ctx, e.user.ID, e.match.ID, ""); err != nil || got.State != "" {
		t.Errorf("after discard = %q, %v", got.State, err)
	}
}

func TestPrintAfterAStopPrintsNothing(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Approve(ctx, e.user.ID, e.match.ID, ApproveRequest{}); err != nil {
		t.Fatal(err)
	}
	// the user presses Stop before the worker prints
	if _, err := e.repo.UserJobMatchRepository.CancelQueued(ctx, e.user.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Print(ctx, e.user.ID, e.match.ID, false); err != nil {
		t.Fatal(err)
	}
	m := e.reload(t)
	if *m.TailoredState != tailorstateenum.PROPOSED || m.TailoredKey != nil || len(e.store.Objects) != 0 {
		t.Errorf("after a stop: state %s, key %v, files %v", *m.TailoredState, m.TailoredKey, len(e.store.Objects))
	}
}

func TestNormalApprovalAndSweepRemoveTheTailoredFile(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	printed := func() string {
		t.Helper()
		if _, err := e.svc.Tailor(ctx, e.user.ID, e.match.ID); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.Approve(ctx, e.user.ID, e.match.ID, ApproveRequest{}); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.Print(ctx, e.user.ID, e.match.ID, false); err != nil {
			t.Fatal(err)
		}
		key, _, ok := e.reload(t).TailoredFile()
		if !ok {
			t.Fatal("not printed")
		}
		return key
	}
	back := func(status matchstatusenum.MatchStatus) {
		t.Helper()
		if _, err := e.repo.UserJobMatchRepository.UpdateStatus(ctx, e.match.ID,
			[]matchstatusenum.MatchStatus{matchstatusenum.QUEUED}, status, nil, nil); err != nil {
			t.Fatal(err)
		}
	}

	// sent back to review, then approved with the user's own resume: the tailored one goes
	key := printed()
	back(matchstatusenum.REVIEW)
	matchSvc := matching.NewMatchingService(e.repo, e.queue, nil, e.store, plantest.New(e.tx), matching.Settings{})
	if _, err := matchSvc.ApproveMatch(ctx, e.user.ID, e.match.ID, matching.ApproveRequest{}); err != nil {
		t.Fatal(err)
	}
	if m := e.reload(t); m.TailoredState != nil || e.store.Has(key) {
		t.Errorf("a normal approval kept the tailored resume (state %v, file %v)", m.TailoredState, e.store.Has(key))
	}

	// stopped long ago: the daily cleanup deletes it
	back(matchstatusenum.REVIEW)
	key = printed()
	back(matchstatusenum.CANCELLED)
	if err := e.tx.Exec(`UPDATE user_job_matches SET updated_at = now() - interval '10 days' WHERE id = ?`, e.match.ID).Error; err != nil {
		t.Fatal(err)
	}
	cleanup := maintenance.NewMaintenanceService(e.repo, e.store, maintenance.Settings{TailoredKeep: 7 * 24 * time.Hour, TailoredBatch: 10})
	if _, err := cleanup.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if m := e.reload(t); m.TailoredKey != nil || e.store.Has(key) {
		t.Errorf("the sweep kept a stopped match's tailored file")
	}
}

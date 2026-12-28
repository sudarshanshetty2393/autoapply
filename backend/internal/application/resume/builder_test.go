package resume

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// textPrinter stands in for Chrome: it "prints" the page's text into a simple real-text PDF.
type textPrinter struct{ printed int }

func (p *textPrinter) PDF(_ context.Context, html []byte) ([]byte, error) {
	p.printed++
	return testutil.MakePDF("Experience", "Built payment APIs in Java handling 20,000 requests a day",
		"Education", "Skills", "Java, Spring Boot", strings.Repeat("words ", 50)), nil
}

func TestBuilderRewritesChecksAndSavesADraft(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()
	ai := &fakeAI{}
	printer := &textPrinter{}
	e.svc.embedder, e.svc.printer = ai, printer
	e.svc.settings.Builder = BuilderSettings{}
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.REWORDING, 1))

	r := e.upload(t, "Java", "Experience", "Backend Developer, Acme", "Built payment APIs in Java handling 20,000 requests a day",
		"Education", "Skills", "Java, Spring Boot")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, false); err != nil {
		t.Fatal(err)
	}

	start, err := e.svc.StartBuilder(ctx, e.user.ID, r.Id)
	if err != nil || len(start.Doc.Experience) != 1 || start.RewritesLeft != 1 || start.Contact.Email == "" {
		t.Fatalf("start = %+v, %v", start, err)
	}

	// the rewrite keeps the summary, refuses the Kubernetes bullet and skill, and uses the one rewording
	rw, err := e.svc.RewriteForBuilder(ctx, e.user.ID, r.Id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rw.Doc.Summary, "Backend developer building") ||
		rw.Doc.Experience[0].Bullets[0] != start.Doc.Experience[0].Bullets[0] || rw.RewritesLeft != 0 {
		t.Errorf("rewrite = %+v", rw)
	}
	if len(rw.Removed) != 2 {
		t.Errorf("removed = %+v, want the bullet and the skill", rw.Removed)
	}
	if _, err := e.svc.RewriteForBuilder(ctx, e.user.ID, r.Id); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("a second rewrite over the limit = %v", err)
	}

	// a failed AI call doesn't use up a rewrite
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.REWORDING, 2))
	ai.fail = true
	if _, err := e.svc.RewriteForBuilder(ctx, e.user.ID, r.Id); err == nil || err.Code != httperror.SERVICE_UNAVAILABLE {
		t.Errorf("failed rewrite = %v", err)
	}
	if again, _ := e.svc.StartBuilder(ctx, e.user.ID, r.Id); again.RewritesLeft != 1 {
		t.Errorf("rewrites left after a failure = %d", again.RewritesLeft)
	}

	req := BuilderDocRequest{Doc: rw.Doc, Template: resumedoc.Classic}
	preview, err := e.svc.PreviewBuilder(ctx, e.user.ID, r.Id, req)
	if err != nil || preview.Report.Score == 0 || !strings.Contains(preview.HTML, "Backend developer building") {
		t.Fatalf("preview = %d, %v", preview.Report.Score, err)
	}

	// saving works while the resume is locked; the draft waits for the worker to print it
	saved, err := e.svc.SaveBuilder(ctx, e.user.ID, r.Id, req)
	if err != nil || saved.DraftVersion == nil || saved.DraftVersion.ExtractionStatus != extractionstatusenum.PENDING {
		t.Fatalf("save = %+v, %v", saved.DraftVersion, err)
	}
	last := e.queue.Jobs[len(e.queue.Jobs)-1]
	job, ok := last.(queue.RenderResumeArgs)
	if !ok || job.VersionId != saved.DraftVersion.Id || job.Template != resumedoc.Classic {
		t.Fatalf("queued %#v", last)
	}

	// it can't be confirmed before its PDF exists
	if _, err := e.svc.ConfirmResume(ctx, e.user.ID, r.Id); err == nil || err.Code != httperror.CONFLICT {
		t.Fatalf("confirming an unprinted draft = %v", err)
	}

	// saved again before the first print ran: the stale print stores nothing and brings nothing back
	stale := job
	staleKey := saved.DraftVersion.Id
	saved, err = e.svc.SaveBuilder(ctx, e.user.ID, r.Id, req)
	if err != nil {
		t.Fatal(err)
	}
	job = e.queue.Jobs[len(e.queue.Jobs)-1].(queue.RenderResumeArgs)
	if err := e.svc.RenderVersion(ctx, stale.VersionId, stale.Template, false); err != nil {
		t.Fatal(err)
	}
	if gone, _ := e.repo.ResumeVersionRepository.GetById(ctx, staleKey, nil); gone != nil || printer.printed != 0 {
		t.Errorf("the replaced draft came back (%v) or was printed (%d)", gone != nil, printer.printed)
	}

	// a save from a builder opened on an older version is refused
	if _, err := e.svc.SaveBuilder(ctx, e.user.ID, r.Id, BuilderDocRequest{
		BaseVersionId: "OLDVERSION", Doc: rw.Doc,
		Template: resumedoc.Modern,
	}); err == nil || err.Code != httperror.CONFLICT {
		t.Errorf("an outdated save = %v", err)
	}

	if err := e.svc.RenderVersion(ctx, job.VersionId, job.Template, false); err != nil {
		t.Fatal(err)
	}
	v, _ := e.repo.ResumeVersionRepository.GetById(ctx, job.VersionId, nil)
	if v.ExtractionStatus != extractionstatusenum.DONE || v.Ats.Val == nil || v.SizeBytes == 0 || !e.store.Has(v.StorageKey) ||
		v.Status != versionstatusenum.DRAFT || v.FocusAt == nil {
		t.Fatalf("printed version = %+v", v)
	}
	// a second run (a retry) prints nothing again
	if err := e.svc.RenderVersion(ctx, job.VersionId, job.Template, false); err != nil || printer.printed != 1 {
		t.Errorf("printed %d times, %v", printer.printed, err)
	}

	// confirming it re-reads the file without another AI reading of the focus
	sentBefore := len(ai.sent)
	ai.fail = false
	if _, err := e.svc.ConfirmResume(ctx, e.user.ID, r.Id); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ExtractText(ctx, job.VersionId, false); err != nil {
		t.Fatal(err)
	}
	if len(ai.sent) != sentBefore {
		t.Errorf("confirming a built version called the AI %d times", len(ai.sent)-sentBefore)
	}

	// someone else can't use it
	if _, err := e.svc.StartBuilder(ctx, e.other.ID, r.Id); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("another user started the builder: %v", err)
	}
}

func TestStalePrintLeavesNoFile(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()
	e.svc.embedder, e.svc.printer = &fakeAI{}, &textPrinter{}
	e.svc.settings.Builder = BuilderSettings{}
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.REWORDING, 1))

	r := e.upload(t, "Java", "Experience", "Built payment APIs in Java handling 20,000 requests a day", "Education", "Skills")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, false); err != nil {
		t.Fatal(err)
	}
	start, _ := e.svc.StartBuilder(ctx, e.user.ID, r.Id)
	saved, err := e.svc.SaveBuilder(ctx, e.user.ID, r.Id, BuilderDocRequest{
		BaseVersionId: start.BaseVersionId, Doc: start.Doc,
		Template: resumedoc.Modern,
	})
	if err != nil {
		t.Fatal(err)
	}
	draft, _ := e.repo.ResumeVersionRepository.GetById(ctx, saved.DraftVersion.Id, nil)

	// the draft is deleted with its resume while the worker prints it
	e.now = e.now.Add(25 * time.Hour)
	if err := e.svc.DeleteResume(ctx, e.user.ID, r.Id); err != nil {
		t.Fatal(err)
	}
	// the print had read the row before the delete: it runs on that copy
	e.svc.versionRepo = staleRepo{e.repo.ResumeVersionRepository, draft}
	if err := e.svc.RenderVersion(ctx, draft.ID, resumedoc.Modern, false); err != nil {
		t.Fatal(err)
	}
	if e.store.Has(draft.StorageKey) {
		t.Error("the print stored a file for a deleted draft")
	}
	e.svc.versionRepo = e.repo.ResumeVersionRepository
	if again, _ := e.repo.ResumeVersionRepository.GetById(ctx, draft.ID, nil); again != nil {
		t.Error("the deleted draft came back")
	}
}

// staleRepo answers GetById with a copy read before a change, like a worker that read the row just before it.
type staleRepo struct {
	repository.ResumeVersionRepository
	stale *entity.ResumeVersion
}

func (s staleRepo) GetById(_ context.Context, _ string, _ *gorm.DB) (*entity.ResumeVersion, httperror.AppError) {
	c := *s.stale
	return &c, nil
}

package writer

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/printstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// fakeResumes stands in for the user's resumes; uploads make real rows so links hold.
type fakeResumes struct {
	tx       *gorm.DB
	demanded int
	uploads  []resume.UploadResumeRequest
	replaced []string
	seen     resumedoc.Doc
}

func (f *fakeResumes) Contact(context.Context, string) resumedoc.Contact {
	return resumedoc.Contact{Name: "Arjun Mehta", Email: "arjun@example.test", Links: []string{}}
}

func (f *fakeResumes) StartBuilder(context.Context, string, string) (resume.BuilderResponse, httperror.AppError) {
	return resume.BuilderResponse{Contact: f.Contact(context.Background(), ""), Doc: resumedoc.Doc{Skills: []string{"Go", "Kafka"}}}, nil
}

func (f *fakeResumes) SkillDemand(context.Context, string) ([]ats.Keyword, int, string) {
	f.demanded++
	return []ats.Keyword{{Skill: "Go", Share: 1}}, 12, ats.SourceMatches
}

func (f *fakeResumes) RewriteDoc(
	_ context.Context, _ string, doc resumedoc.Doc, _ string, _ []string, _ []string,
) (resumedoc.Doc, []resumedoc.Removed, httperror.AppError) {
	f.seen = doc
	out := doc.Clone()
	out.Experience[0].Bullets[0] = "Built payment APIs in Go"
	return out, []resumedoc.Removed{}, nil
}

func (f *fakeResumes) RewritesLeft(context.Context, string) (int, httperror.AppError) { return 4, nil }

func (f *fakeResumes) ListResumes(_ context.Context, userId string) (resume.ResumeListResponse, httperror.AppError) {
	var rows []entity.Resume
	f.tx.Where("user_id = ?", userId).Find(&rows)
	out := resume.ResumeListResponse{}
	for _, r := range rows {
		out.Resumes = append(out.Resumes, resume.ResumeResponse{Id: r.ID})
	}
	return out, nil
}

func (f *fakeResumes) UploadResume(_ context.Context, userId string, req resume.UploadResumeRequest) (resume.ResumeResponse, httperror.AppError) {
	f.uploads = append(f.uploads, req)
	r := entity.Resume{UserId: userId, Name: req.Name, RoleTags: []string{}, Skills: []string{}, State: resumestateenum.DRAFT}
	if err := f.tx.Create(&r).Error; err != nil {
		return resume.ResumeResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, err.Error())
	}
	return resume.ResumeResponse{Id: r.ID}, nil
}

func (f *fakeResumes) ReplaceFile(_ context.Context, _ string, id string, _ resume.FileUpload) (resume.ResumeResponse, httperror.AppError) {
	f.replaced = append(f.replaced, id)
	return resume.ResumeResponse{Id: id}, nil
}

type fakePrinter struct{ html string }

func (p *fakePrinter) PDF(_ context.Context, html []byte) ([]byte, error) {
	p.html = string(html)
	return []byte("%PDF-1.4 written"), nil
}

type env struct {
	tx          *gorm.DB
	svc         *writerService
	resumes     *fakeResumes
	printer     *fakePrinter
	store       *storagetest.MemoryStorage
	queue       *queue.RecordingQueue
	user, other entity.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	tx := testutil.TxDB(t)
	e := &env{
		tx: tx, resumes: &fakeResumes{tx: tx}, printer: &fakePrinter{}, store: storagetest.NewMemoryStorage(), queue: &queue.RecordingQueue{},
		user: testutil.CreateUser(t, tx, "writer@example.test"), other: testutil.CreateUser(t, tx, "writer-other@example.test"),
	}
	e.svc = NewWriterService(repository.NewWrittenResumeRepository(tx), e.queue, e.store, e.resumes, e.printer,
		plantest.With(tx, plantest.Only(featureenum.WRITTEN_RESUMES, 3)), Settings{
			MaxSourceBytes: 64 << 10, MaxTargetChars: 2000, MaxNameLength: 60, DemandFor: time.Minute, PrintMaxAttempts: 3,
			Scale: ats.Scale{Max: 86, StrongFrom: 75, AlmostFrom: 60},
		}).(*writerService)
	return e
}

func ok[T any](t *testing.T) func(T, httperror.AppError) T {
	return func(v T, err httperror.AppError) T {
		t.Helper()
		if err != nil {
			t.Fatalf("failed: %s", err.Message)
		}
		return v
	}
}

func TestWriteSavePrintAndUse(t *testing.T) {
	e := newEnv(t)
	ctx, me := context.Background(), e.user.ID

	d := ok[DetailResponse](t)(e.svc.Create(ctx, me, CreateRequest{Name: "Backend", Start: StartBlank}))
	if !strings.Contains(d.Source, `\name{Arjun Mehta}`) || d.Score == nil || *d.Score > 86 || d.Revision != 1 || d.PrintState != printstateenum.NONE {
		t.Fatalf("created = %+v", d)
	}
	p := ok[PreviewResponse](t)(e.svc.Preview(ctx, me, PreviewRequest{Source: d.Source, Template: resumedoc.Latex}))
	if len(p.Problems) != 0 || !strings.Contains(p.HTML, "Arjun Mehta") || strings.Contains(p.HTML, "write over it") || len(p.Doc.Experience) != 1 {
		t.Errorf("the example must read cleanly: %+v", p.Problems)
	}

	// the form's fields come back as source
	doc := p.Doc
	doc.Summary = "New summary"
	form := ok[PreviewResponse](t)(e.svc.Preview(ctx, me, PreviewRequest{Doc: &doc, Contact: &p.Contact, Template: "MODERN"}))
	if !strings.Contains(form.Source, "New summary") {
		t.Errorf("source from the form = %s", form.Source)
	}
	if e.resumes.demanded != 1 {
		t.Errorf("the jobs' skills were read %d times, want once", e.resumes.demanded)
	}

	save := SaveRequest{Name: "Backend", Doc: &doc, Contact: &p.Contact, Template: "MODERN", Revision: 1}
	if s := ok[SaveResponse](t)(e.svc.Save(ctx, me, d.Id, save)); s.Revision != 2 {
		t.Errorf("saved = %+v", s)
	}
	if _, err := e.svc.Save(ctx, me, d.Id, save); err == nil || err.Code != httperror.CONFLICT {
		t.Errorf("a save from an old revision: %+v", err)
	}

	// no PDF, no use; then printed once, not twice
	if _, err := e.svc.Use(ctx, me, d.Id); err == nil {
		t.Error("used without a PDF")
	}
	if s := ok[DetailResponse](t)(e.svc.StartPrint(ctx, me, d.Id)); s.PrintState != printstateenum.PRINTING {
		t.Errorf("state = %s", s.PrintState)
	}
	if err := e.svc.Print(ctx, me, d.Id, true); err != nil {
		t.Fatal(err.Message)
	}
	if s := ok[DetailResponse](t)(e.svc.StartPrint(ctx, me, d.Id)); s.PrintState != printstateenum.READY || s.PrintRevision != 2 || len(e.queue.Kinds()) != 1 {
		t.Errorf("after printing = %+v, queued %v", s, e.queue.Kinds())
	}
	file, name, err := e.svc.File(ctx, me, d.Id)
	if err != nil || name != "Arjun-Mehta-Backend.pdf" {
		t.Fatalf("file %q %+v", name, err)
	}
	if b, _ := io.ReadAll(file.Body); string(b) != "%PDF-1.4 written" {
		t.Errorf("pdf = %q", b)
	}

	// the first use makes a resume, the next a new version of it
	first := ok[UseResponse](t)(e.svc.Use(ctx, me, d.Id))
	second := ok[UseResponse](t)(e.svc.Use(ctx, me, d.Id))
	if first.Replaced || !second.Replaced || first.ResumeId != second.ResumeId || len(e.resumes.uploads) != 1 || len(e.resumes.replaced) != 1 {
		t.Errorf("first %+v second %+v", first, second)
	}

	// an edit makes the PDF old
	save.Revision = 2
	ok[SaveResponse](t)(e.svc.Save(ctx, me, d.Id, save))
	if _, _, err := e.svc.File(ctx, me, d.Id); err == nil {
		t.Error("an outdated PDF was given out")
	}
	if _, _, err := e.svc.Tex(ctx, me, d.Id); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("the Overleaf file on Free: %v", err)
	}
	plantest.Give(t, e.tx, me, planenum.PRO)
	if text, name, err := e.svc.Tex(ctx, me, d.Id); err != nil || !strings.Contains(text, `\documentclass`) || name != "Arjun-Mehta-Backend.tex" {
		t.Errorf("tex %q %+v", name, err)
	}

	// deleting takes the file with it
	if err := e.svc.Delete(ctx, me, d.Id); err != nil {
		t.Fatal(err.Message)
	}
	if _, err := e.svc.Get(ctx, me, d.Id); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("after delete: %+v", err)
	}
}

func TestWrittenResumesArePrivateAndLimited(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	mine := ok[DetailResponse](t)(e.svc.Create(ctx, e.user.ID, CreateRequest{Name: "Mine", Start: StartResume, ResumeId: "R"}))
	if !strings.Contains(mine.Source, "Go, Kafka") {
		t.Errorf("source = %s", mine.Source)
	}

	other := e.other.ID
	if _, err := e.svc.Get(ctx, other, mine.Id); err == nil {
		t.Error("someone else read it")
	}
	if _, err := e.svc.Save(ctx, other, mine.Id, SaveRequest{Name: "x", Template: "MODERN", Revision: 1}); err == nil {
		t.Error("someone else saved it")
	}
	if err := e.svc.Delete(ctx, other, mine.Id); err == nil {
		t.Error("someone else deleted it")
	}
	if l := ok[ListResponse](t)(e.svc.List(ctx, other)); len(l.Resumes) != 0 {
		t.Errorf("their list = %+v", l)
	}

	ok[DetailResponse](t)(e.svc.Copy(ctx, e.user.ID, mine.Id))
	ok[DetailResponse](t)(e.svc.Create(ctx, e.user.ID, CreateRequest{Name: "Pasted", Start: StartPaste, Source: "\\section{Skills}\nGo"}))
	if _, err := e.svc.Create(ctx, e.user.ID, CreateRequest{Name: "Fourth", Start: StartBlank}); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("over the limit: %+v", err)
	}
	for _, src := range []string{" ", "hello there", strings.Repeat("a", 70<<10)} {
		if _, err := e.svc.Create(ctx, other, CreateRequest{Name: "Bad", Start: StartPaste, Source: src}); err == nil {
			t.Errorf("pasted %.10q was accepted", src)
		}
	}
}

func TestRewordKeepsContactAwayAndBoldInPlace(t *testing.T) {
	e := newEnv(t)
	src := "\\name{Arjun Mehta}\n\\email{arjun@example.test}\n\\section{Experience}\n\\role{Dev}{Acme}{}{2023}{Present}\n" +
		"\\begin{itemize}\n\\item Made APIs in \\textbf{Go}\n\\item Runs \\textbf{Kafka}\n\\end{itemize}"
	r := ok[RewordResponse](t)(e.svc.Reword(context.Background(), e.user.ID, RewordRequest{Source: src}))
	if r.Changed != 1 || !strings.Contains(r.Source, "Built payment APIs in Go") || !strings.Contains(r.Source, `Runs \textbf{Kafka}`) ||
		!strings.Contains(r.Source, "arjun@example.test") {
		t.Errorf("reworded = %+v", r)
	}
	if text := e.resumes.seen.Text(); strings.Contains(text, "arjun") || strings.Contains(text, "**") {
		t.Errorf("sent to the AI: %s", text)
	}
}

func TestScoredAgainstAPastedJob(t *testing.T) {
	e := newEnv(t)
	src := "\\name{A}\n\\section{Skills}\nGo, Kafka"
	p := ok[PreviewResponse](t)(e.svc.Preview(context.Background(), e.user.ID, PreviewRequest{Source: src, Template: "LATEX", Target: "Skills: Go, Kubernetes"}))
	have := map[string]bool{}
	for _, k := range p.Report.Keywords {
		have[k.Skill] = k.Have
	}
	if p.Report.Source != ats.SourceJob || !have["Go"] || have["Kubernetes"] || len(have) != 2 {
		t.Errorf("keywords = %+v", p.Report.Keywords)
	}
}

// a save whose answer got lost is sent again by the same editor; one from another tab in between is still refused
func TestALostAnswerIsNotAConflict(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	w, err := e.svc.Create(ctx, e.user.ID, CreateRequest{Name: "Mine", Start: StartBlank})
	if err != nil {
		t.Fatal(err)
	}
	save := func(editor string, n int, revision int, source string) (int, httperror.AppError) {
		r, err := e.svc.Save(ctx, e.user.ID, w.Id, SaveRequest{
			Name: "Mine", Source: source, Template: resumedoc.Latex, Revision: revision, Editor: editor, Save: n,
		})
		return r.Revision, err
	}
	if rev, err := save("a", 1, 1, "one"); err != nil || rev != 2 {
		t.Fatalf("rev %d err %v", rev, err)
	}
	if rev, err := save("a", 2, 1, "two"); err != nil || rev != 3 { // the answer to save 1 never came
		t.Fatalf("rev %d err %v", rev, err)
	}
	if _, err := save("a", 1, 1, "one"); err == nil { // save 1 itself arriving late must not bring old text back
		t.Error("an older save of the same editor was stored")
	}
	if _, err := save("b", 1, 3, "from b"); err != nil {
		t.Fatal(err)
	}
	if _, err := save("a", 3, 3, "three"); err == nil {
		t.Error("another tab saved meanwhile: must be refused")
	}
	if got, _ := e.svc.Get(ctx, e.user.ID, w.Id); got.Source != "from b" {
		t.Errorf("source = %q", got.Source)
	}
}

func TestPrintingTwiceLeavesNoStrayFile(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	w, _ := e.svc.Create(ctx, e.user.ID, CreateRequest{Name: "Mine", Start: StartBlank})
	repo := e.svc.repo
	if ok, err := repo.Printed(ctx, e.user.ID, w.Id, 1, "first", nil); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, _ := repo.Printed(ctx, e.user.ID, w.Id, 1, "second", nil); ok {
		t.Error("the second print of the same text replaced the first, whose file nobody would delete")
	}
}

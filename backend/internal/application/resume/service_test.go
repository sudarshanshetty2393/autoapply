package resume

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

type env struct {
	tx      *gorm.DB
	svc     *resumeService
	store   *storagetest.MemoryStorage
	queue   *queue.RecordingQueue
	user    entity.User
	other   entity.User
	now     time.Time
	repo    repository.Repository
	pdfText func(lines ...string) FileUpload
}

func newEnv(t *testing.T) *env {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)

	e := &env{
		store: storagetest.NewMemoryStorage(),
		queue: &queue.RecordingQueue{},
		user:  testutil.CreateUser(t, tx, "resume-owner@example.test"),
		other: testutil.CreateUser(t, tx, "resume-other@example.test"),
		now:   time.Date(2026, 10, 4, 10, 0, 0, 0, time.UTC),
		repo:  repo,
	}

	e.svc = NewResumeService(repo.ResumeRepository, repo.ResumeVersionRepository, repo.UserRepository, repo.Transactor,
		e.store, e.queue, repo.SkillDemandRepository, repo.SearchProfileRepository,
		repo.ProfileRepository, plantest.New(tx), nil, pdftext.Extractor{BinPath: "pdftotext", Timeout: 10 * time.Second}, nil, nil,
		Settings{
			MaxFileSizeBytes: 2 << 20, LockDuration: 24 * time.Hour, MaxNameLength: 60,
			MaxRoleTags: 10, MaxSkills: 50, ExtractMaxAttempts: 3, Location: time.UTC,
		}).(*resumeService)
	e.svc.now = func() time.Time { return e.now }
	e.tx = tx
	plantest.Give(t, tx, e.user.ID, planenum.PRO)
	plantest.Give(t, tx, e.other.ID, planenum.PRO)

	e.pdfText = func(lines ...string) FileUpload {
		return FileUpload{FileName: "my resume.pdf", Data: testutil.MakePDF(lines...)}
	}

	return e
}

func (e *env) upload(t *testing.T, name string, lines ...string) ResumeResponse {
	t.Helper()

	resp, err := e.svc.UploadResume(context.Background(), e.user.ID, UploadResumeRequest{
		Name: name, RoleTags: []string{"Backend", " backend ", "SDE-1"}, File: e.pdfText(lines...),
	})
	if err != nil {
		t.Fatalf("upload %s: %+v", name, err)
	}

	return resp
}

func wantErr(t *testing.T, err httperror.AppError, code int, contains string) {
	t.Helper()

	if err == nil || err.Code != code || !strings.Contains(err.Message, contains) {
		t.Fatalf("got %+v, want %d containing %q", err, code, contains)
	}
}

func TestUploadCreatesDraftAndEnforcesSlots(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	first := e.upload(t, "Backend – Java", "Java Spring Boot")

	if first.State != resumestateenum.DRAFT || first.LockState != LockStateDraft || first.DraftVersion == nil {
		t.Fatalf("first = %+v", first)
	}
	if first.CurrentVersion != nil || first.IsActive || first.IsDefault {
		t.Errorf("a draft must not be in use: %+v", first)
	}
	if len(first.RoleTags) != 2 || first.DraftVersion.FileName != "my resume.pdf" {
		t.Errorf("tags/file name = %v %q", first.RoleTags, first.DraftVersion.FileName)
	}
	if len(e.queue.Jobs) != 0 {
		t.Errorf("upload must not queue extraction: %v", e.queue.Kinds())
	}

	key := StorageKey(e.user.ID, first.Id, 1, first.DraftVersion.Id)
	if !e.store.Has(key) {
		t.Errorf("file not stored at %s", key)
	}

	for i := 2; i <= 5; i++ {
		e.upload(t, "Resume", "Go")
	}

	_, err := e.svc.UploadResume(ctx, e.user.ID, UploadResumeRequest{Name: "Sixth", File: e.pdfText("x")})
	wantErr(t, err, httperror.PAYMENT_REQUIRED, "room for 5 resumes")

	if len(e.store.Objects) != 5 {
		t.Errorf("stored files = %d, want 5", len(e.store.Objects))
	}

	list, _ := e.svc.ListResumes(ctx, e.user.ID)
	if list.Used != 5 || list.Limit != 5 {
		t.Errorf("used/limit = %d/%d", list.Used, list.Limit)
	}

	otherList, _ := e.svc.ListResumes(ctx, e.other.ID)
	if otherList.Used != 0 {
		t.Errorf("other user sees %d resumes", otherList.Used)
	}
}

func TestUploadRejectsBadFiles(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	_, err := e.svc.UploadResume(ctx, e.user.ID, UploadResumeRequest{Name: "x", File: FileUpload{FileName: "a.pdf", Data: []byte("PK\x03\x04 docx")}})
	wantErr(t, err, httperror.UNSUPPORTED_MEDIA_TYPE, "only PDF")

	big := append([]byte("%PDF-1.4\n"), make([]byte, 2<<20)...)
	_, err = e.svc.UploadResume(ctx, e.user.ID, UploadResumeRequest{Name: "x", File: FileUpload{Data: big}})
	wantErr(t, err, httperror.PAYLOAD_TOO_LARGE, "larger than 2 MB")

	_, err = e.svc.UploadResume(ctx, e.user.ID, UploadResumeRequest{Name: "  ", File: e.pdfText("x")})
	wantErr(t, err, httperror.BAD_REQUEST, "name must be")
}

func TestDraftReplaceOverwritesDraft(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Backend", "first file")
	oldKey := StorageKey(e.user.ID, r.Id, 1, r.DraftVersion.Id)

	replaced, err := e.svc.ReplaceFile(ctx, e.user.ID, r.Id, e.pdfText("second file"))
	if err != nil {
		t.Fatal(err)
	}

	if replaced.DraftVersion.VersionNo != 1 || replaced.DraftVersion.Id == r.DraftVersion.Id {
		t.Errorf("draft = %+v, want new v1", replaced.DraftVersion)
	}
	if e.store.Has(oldKey) {
		t.Error("replaced draft file should be deleted")
	}

	_, err = e.svc.ReplaceFile(ctx, e.user.ID, r.Id, e.pdfText("second file"))
	wantErr(t, err, httperror.CONFLICT, "identical")
}

func TestConfirmLockAndNewVersion(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Backend", "v1 text")

	confirmed, err := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	if err != nil {
		t.Fatal(err)
	}

	if confirmed.State != resumestateenum.CONFIRMED || confirmed.LockState != LockStateLocked ||
		!confirmed.IsActive || !confirmed.IsDefault || confirmed.DraftVersion != nil {
		t.Fatalf("confirmed = %+v", confirmed)
	}
	if confirmed.CurrentVersion.Status != versionstatusenum.CONFIRMED ||
		confirmed.CurrentVersion.ExtractionStatus != extractionstatusenum.PENDING {
		t.Errorf("version = %+v", confirmed.CurrentVersion)
	}
	if !confirmed.LockedUntil.Equal(e.now.Add(24 * time.Hour)) {
		t.Errorf("locked until = %v", confirmed.LockedUntil)
	}
	if kinds := e.queue.Kinds(); len(kinds) != 1 || kinds[0] != queue.KindExtractResumeText {
		t.Errorf("queued = %v", kinds)
	}

	_, err = e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	wantErr(t, err, httperror.CONFLICT, MsgNothingToConfirm)

	// inside the lock: content changes wait, usage changes are allowed
	_, err = e.svc.ReplaceFile(ctx, e.user.ID, r.Id, e.pdfText("v2 text"))
	wantErr(t, err, httperror.CONFLICT, "locked until 2026-10-05 10:00")

	name := "Renamed"
	_, err = e.svc.UpdateResume(ctx, e.user.ID, r.Id, UpdateResumeRequest{Name: &name})
	wantErr(t, err, httperror.CONFLICT, "locked until")

	err = e.svc.DeleteResume(ctx, e.user.ID, r.Id)
	wantErr(t, err, httperror.CONFLICT, "locked until")

	withSkills, err := e.svc.ConfirmSkills(ctx, e.user.ID, r.Id, ConfirmSkillsRequest{Skills: []string{"golang", "Go", "k8s", " "}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(withSkills.Skills, ",") != "Go,Kubernetes" || withSkills.SkillsConfirmedAt == nil {
		t.Errorf("skills = %v", withSkills.Skills)
	}

	// after the lock: a new upload is a draft; v1 stays in use until confirmed
	e.now = e.now.Add(24*time.Hour + time.Minute)

	withDraft, err := e.svc.ReplaceFile(ctx, e.user.ID, r.Id, e.pdfText("v2 text"))
	if err != nil {
		t.Fatal(err)
	}
	if withDraft.LockState != LockStateEditable || withDraft.DraftVersion.VersionNo != 2 || withDraft.CurrentVersion.VersionNo != 1 {
		t.Fatalf("after replace = %+v", withDraft)
	}

	again, err := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	if err != nil {
		t.Fatal(err)
	}
	if again.CurrentVersion.VersionNo != 2 || again.LockState != LockStateLocked {
		t.Errorf("after second confirm = %+v", again)
	}

	detail, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	if len(detail.Versions) != 2 || detail.Versions[1].Status != versionstatusenum.SUPERSEDED {
		t.Errorf("versions = %+v", detail.Versions)
	}
}

func TestDefaultRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	a := e.upload(t, "A", "a")
	b := e.upload(t, "B", "b")

	isDefault, isActive := true, false

	_, err := e.svc.UpdateResume(ctx, e.user.ID, a.Id, UpdateResumeRequest{IsDefault: &isDefault})
	wantErr(t, err, httperror.CONFLICT, MsgConfirmFirst)

	_, _ = e.svc.ConfirmResume(ctx, e.user.ID, a.Id)
	bConfirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, b.Id)
	if bConfirmed.IsDefault {
		t.Error("only the first confirmed resume becomes default automatically")
	}

	_, err = e.svc.UpdateResume(ctx, e.user.ID, a.Id, UpdateResumeRequest{IsActive: &isActive})
	wantErr(t, err, httperror.CONFLICT, MsgChooseOtherDef)

	newDefault, err := e.svc.UpdateResume(ctx, e.user.ID, b.Id, UpdateResumeRequest{IsDefault: &isDefault})
	if err != nil || !newDefault.IsDefault {
		t.Fatalf("make b default: %+v %+v", newDefault, err)
	}

	list, _ := e.svc.ListResumes(ctx, e.user.ID)
	defaults := 0
	for _, r := range list.Resumes {
		if r.IsDefault {
			defaults++
		}
	}
	if defaults != 1 || list.Resumes[0].Id != b.Id {
		t.Errorf("defaults = %d, first = %s", defaults, list.Resumes[0].Name)
	}

	// deleting the default (after its lock) moves default to the other confirmed resume
	e.now = e.now.Add(25 * time.Hour)
	if err := e.svc.DeleteResume(ctx, e.user.ID, b.Id); err != nil {
		t.Fatal(err)
	}

	after, _ := e.svc.ListResumes(ctx, e.user.ID)
	if after.Used != 1 || !after.Resumes[0].IsDefault {
		t.Errorf("after delete = %+v", after)
	}

	if !e.store.Has(StorageKey(e.user.ID, b.Id, 1, bConfirmed.CurrentVersion.Id)) {
		t.Error("a confirmed version's file must be kept for history")
	}
}

func TestDeleteDraftRemovesEverything(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Draft", "x")
	if err := e.svc.DeleteResume(ctx, e.user.ID, r.Id); err != nil {
		t.Fatal(err)
	}

	if len(e.store.Objects) != 0 {
		t.Error("draft file should be deleted")
	}

	_, err := e.svc.GetResume(ctx, e.user.ID, r.Id)
	wantErr(t, err, httperror.NOT_FOUND, MsgResumeNotFound)
}

func TestViewAndIsolation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Backend", "hello")

	file, err := e.svc.GetFile(ctx, e.user.ID, r.Id, "")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(file.Body)
	_ = file.Body.Close()

	if !strings.HasPrefix(string(data), "%PDF-") || file.FileName != "my resume.pdf" || file.ContentType != ContentTypePDF {
		t.Errorf("file = %q %s", file.FileName, file.ContentType)
	}

	_, err = e.svc.GetFile(ctx, e.other.ID, r.Id, "")
	wantErr(t, err, httperror.NOT_FOUND, MsgResumeNotFound)

	_, err = e.svc.GetResume(ctx, e.other.ID, r.Id)
	wantErr(t, err, httperror.NOT_FOUND, MsgResumeNotFound)

	_, err = e.svc.GetFile(ctx, e.user.ID, r.Id, "nonexistent-version")
	wantErr(t, err, httperror.NOT_FOUND, MsgVersionNotFound)
}

func TestExtractText(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Backend", "Backend engineer with Java, Spring Boot and Kafka.", "Java microservices on k8s.")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)

	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, false); err != nil {
		t.Fatal(err)
	}

	detail, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	v := detail.CurrentVersion
	if v.ExtractionStatus != extractionstatusenum.DONE || v.ExtractedAt == nil {
		t.Fatalf("version = %+v", v)
	}
	if strings.Join(v.SuggestedSkills, ",") != "Java,Kafka,Kubernetes,Microservices,Spring Boot" {
		t.Errorf("suggested = %v", v.SuggestedSkills)
	}

	scan := e.upload(t, "Scan")
	scanConfirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, scan.Id)

	if err := e.svc.ExtractText(ctx, scanConfirmed.CurrentVersion.Id, false); err != nil {
		t.Fatalf("no-text PDF must fail without retry, got %+v", err)
	}

	scanDetail, _ := e.svc.GetResume(ctx, e.user.ID, scan.Id)
	if scanDetail.CurrentVersion.ExtractionStatus != extractionstatusenum.FAILED ||
		scanDetail.CurrentVersion.ExtractionError == nil {
		t.Errorf("scan version = %+v", scanDetail.CurrentVersion)
	}
}

func TestExtractRetriesThenFails(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	r := e.upload(t, "Backend", "text")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)

	// file vanished from storage: retry while attempts remain, then mark FAILED
	for k := range e.store.Objects {
		delete(e.store.Objects, k)
	}

	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, false); err == nil {
		t.Fatal("expected a retryable error")
	}

	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, true); err != nil {
		t.Fatalf("final attempt should record FAILED and return nil, got %+v", err)
	}

	detail, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	if detail.CurrentVersion.ExtractionStatus != extractionstatusenum.FAILED {
		t.Errorf("status = %s", detail.CurrentVersion.ExtractionStatus)
	}
}

type recordingListener struct{ users []string }

func (l *recordingListener) ResumeChanged(_ context.Context, userId string) httperror.AppError {
	l.users = append(l.users, userId)
	return nil
}

// fakeAI reads every resume as a Java backend resume, or fails; it records the text it was sent.
type fakeAI struct {
	fail         bool
	failSections bool
	sent         []string
}

func (f *fakeAI) CanEmbed() bool                                   { return false }
func (f *fakeAI) Embed(context.Context, string) ([]float32, error) { return nil, nil }
func (f *fakeAI) HasLLM() bool                                     { return true }
func (f *fakeAI) DescribeResume(_ context.Context, text string) (llm.ResumeFocus, error) {
	f.sent = append(f.sent, text)
	if f.fail {
		return llm.ResumeFocus{}, errors.New("rate limited")
	}
	return llm.ResumeFocus{
		Role: "Java backend developer", MainStack: []string{"Java", "Spring Boot"}, Summary: "Java services.",
		Skills: []string{"Java", "Spring Boot", "Hibernate", "Docker"},
	}, nil
}

func (f *fakeAI) StructureResume(_ context.Context, text string) (llm.ResumeReading, error) {
	f.sent = append(f.sent, text)
	if f.fail || f.failSections {
		return llm.ResumeReading{}, errors.New("rate limited")
	}
	return llm.ResumeReading{Doc: resumedoc.Doc{
		Skills: []string{"Java", "Spring Boot"},
		Experience: []resumedoc.Role{{
			Title: "Backend Developer", Company: "Acme", Start: "Jun 2024", End: "Present",
			Bullets: []string{"Built payment APIs in Java handling 20,000 requests a day"},
		}},
		Headings: []string{"Experience", "Education", "Skills"},
	}, Typos: []llm.Typo{{Wrong: "Sprng", Right: "Spring"}}}, nil
}

func (f *fakeAI) RewriteResume(_ context.Context, doc resumedoc.Doc, _ []string) (resumedoc.Rewrite, string, error) {
	f.sent = append(f.sent, doc.Text())
	if f.fail {
		return resumedoc.Rewrite{}, "", errors.New("rate limited")
	}
	return resumedoc.Rewrite{
		Summary: "Backend developer building payment APIs in Java and Spring Boot.",
		Skills:  []string{"Spring Boot", "Java", "Kubernetes"},
		// the bullet claims Kubernetes, which the resume doesn't have
		Bullets: map[string]string{"E1.1": "Built payment APIs on Kubernetes handling 20,000 requests a day"},
	}, "fake", nil
}

func TestResumeFocusIsReadCaughtUpAndCorrected(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()
	ai := &fakeAI{fail: true}
	e.svc.embedder = ai
	e.svc.settings.DescribeBatch = 10
	heard := &recordingListener{}
	e.svc.listener = heard

	name := "Asha Rao"
	e.user.Name = &name
	if _, err := e.repo.UserRepository.Save(ctx, e.user, nil); err != nil {
		t.Fatal(err)
	}

	r := e.upload(t, "Java", "Asha Rao, asha.rao@example.test, +91 98765 43210", "Java and Spring Boot backend engineer.")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)

	// the AI is busy during extraction: the resume is still extracted, its focus waits
	if err := e.svc.ExtractText(ctx, confirmed.CurrentVersion.Id, false); err != nil {
		t.Fatal(err)
	}
	detail, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	if detail.CurrentVersion.ExtractionStatus != extractionstatusenum.DONE || detail.CurrentVersion.Focus != nil {
		t.Fatalf("version after a failed read = %+v", detail.CurrentVersion)
	}

	for _, leak := range []string{"Asha", "Rao", "asha.rao@", "98765"} {
		if strings.Contains(ai.sent[0], leak) {
			t.Errorf("%q was sent to the AI: %s", leak, ai.sent[0])
		}
	}

	// the catch-up reads it once the AI answers
	ai.fail = false
	if n, err := e.svc.DescribeMissing(ctx); err != nil || n != 1 {
		t.Fatalf("described %d, err %v", n, err)
	}
	detail, _ = e.svc.GetResume(ctx, e.user.ID, r.Id)
	if f := detail.CurrentVersion.Focus; f == nil || f.Role != "Java backend developer" || strings.Join(f.MainStack, ",") != "Java,Spring Boot" {
		t.Fatalf("focus = %+v", detail.CurrentVersion.Focus)
	}
	if got := strings.Join(detail.CurrentVersion.SuggestedSkills, ","); got != "Java,Spring Boot,Hibernate,Docker" {
		t.Errorf("the AI's skills should replace the dictionary's, got %s", got)
	}
	if n, _ := e.svc.DescribeMissing(ctx); n != 0 {
		t.Errorf("a described resume was read again (%d)", n)
	}
	if !slices.Contains(heard.users, e.user.ID) {
		t.Errorf("reading a resume should re-run matching for its owner, heard %v", heard.users)
	}

	// the user's correction sticks
	got, err := e.svc.UpdateFocus(ctx, e.user.ID, r.Id, UpdateFocusRequest{Role: "Java and Kafka developer", MainStack: []string{"java", "kafka", "Java"}})
	if err != nil || got.CurrentVersion.Focus.Role != "Java and Kafka developer" || strings.Join(got.CurrentVersion.Focus.MainStack, ",") != "Java,Kafka" ||
		!got.CurrentVersion.Focus.Edited {
		t.Fatalf("corrected focus = %+v, %v", got.CurrentVersion.Focus, err)
	}

	if _, err := e.svc.UpdateFocus(ctx, e.other.ID, r.Id, UpdateFocusRequest{Role: "x y", MainStack: []string{"Go"}}); err == nil {
		t.Error("another user changed this resume's focus")
	}

	// a re-read keeps the user's correction and refreshes only the skills
	v, verr := e.repo.ResumeVersionRepository.GetById(ctx, got.CurrentVersion.Id, nil)
	if verr != nil || v == nil {
		t.Fatalf("version: %v", verr)
	}
	v.FocusAt, v.SuggestedSkills = nil, []string{"stale"}
	if _, serr := e.repo.ResumeVersionRepository.Save(ctx, *v, nil); serr != nil {
		t.Fatal(serr.Message)
	}
	if n, _ := e.svc.DescribeMissing(ctx); n != 1 {
		t.Fatalf("re-read %d resumes, want 1", n)
	}
	reread, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	if f := reread.CurrentVersion.Focus; f.Role != "Java and Kafka developer" || strings.Join(f.MainStack, ",") != "Java,Kafka" || !f.Edited {
		t.Errorf("the user's correction should survive a re-read, got %+v", f)
	}
	if got := strings.Join(reread.CurrentVersion.SuggestedSkills, ","); got != "Java,Spring Boot,Hibernate,Docker" {
		t.Errorf("a re-read should refresh the skills, got %s", got)
	}
}

func TestUploadGetsAnAtsReportThatCanBeRechecked(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()
	ai := &fakeAI{}
	e.svc.embedder = ai
	e.svc.settings.Ats = AtsSettings{
		DemandDays: 30, MinMatches: 10, CategorySample: 300, Keywords: 15, MinSkillShare: 0.1,
		Scale: ats.Scale{Max: 86, StrongFrom: 75, AlmostFrom: 60},
	}

	r := e.upload(t, "Java", "Experience", "Backend Developer, Acme, Jun 2024 - Present",
		"Built payment APIs in Java handling 20,000 requests a day", "Education", "B.Tech Computer Science", "Skills",
		"Java, Sprng Boot", "asha@example.test +91 98765 43210")
	versionId := r.DraftVersion.Id
	if err := e.svc.ExtractText(ctx, versionId, false); err != nil {
		t.Fatal(err)
	}

	detail, _ := e.svc.GetResume(ctx, e.user.ID, r.Id)
	report := detail.DraftVersion.Ats
	if report == nil || report.Score <= 0 || report.Layout.Pages != 1 {
		t.Fatalf("no ATS report after reading: %+v", detail.DraftVersion)
	}
	if report.Score > 86 || report.MaxScore != 86 || report.Verdict == "" {
		t.Errorf("shown score %d of %d, verdict %q", report.Score, report.MaxScore, report.Verdict)
	}
	typo := false
	for _, f := range report.Findings {
		typo = typo || f.Title == "Spelling mistakes"
	}
	if !typo {
		t.Errorf("the reading's typo isn't in the report: %+v", report.Findings)
	}
	for _, sent := range ai.sent {
		if strings.Contains(sent, "asha@") || strings.Contains(sent, "98765") {
			t.Errorf("contact details sent to the AI: %s", sent)
		}
	}

	// a recheck needs no AI and no file
	ai.fail = true
	stored, _ := e.repo.ResumeVersionRepository.GetById(ctx, versionId, nil)
	if err := e.store.Delete(ctx, stored.StorageKey); err != nil {
		t.Fatal(err)
	}
	again, err := e.svc.RecheckAts(ctx, e.user.ID, r.Id, versionId)
	if err != nil || again.Ats == nil || again.Ats.Score != report.Score {
		t.Fatalf("recheck = %+v, %v", again.Ats, err)
	}

	// someone else's resume is not found
	if _, err := e.svc.RecheckAts(ctx, e.other.ID, r.Id, versionId); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("another user rechecked it: %v", err)
	}
}

func TestAtsCatchUpGivesUpAfterMaxTries(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	e := newEnv(t)
	ctx := context.Background()
	ai := &fakeAI{}
	e.svc.embedder = ai
	e.svc.settings.DescribeBatch = 10
	e.svc.settings.Ats = AtsSettings{MaxTries: 2, Keywords: 15}

	r := e.upload(t, "Java", "Experience", "Built payment APIs in Java handling 20,000 requests a day", "Education", "Skills")
	confirmed, _ := e.svc.ConfirmResume(ctx, e.user.ID, r.Id)
	versionId := confirmed.CurrentVersion.Id

	// the focus is read, the sections never are
	ai.failSections = true
	if err := e.svc.ExtractText(ctx, versionId, false); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := e.svc.DescribeMissing(ctx); err != nil {
			t.Fatal(err)
		}
	}
	v, _ := e.repo.ResumeVersionRepository.GetById(ctx, versionId, nil)
	if v.AtsAttempts != 2 || v.Structured.Val != nil || v.Ats.Val == nil {
		t.Fatalf("attempts %d, sections %v, report %v", v.AtsAttempts, v.Structured.Val != nil, v.Ats.Val != nil)
	}
	left, _ := e.repo.ResumeVersionRepository.GetUndescribed(ctx, 10, 2, nil)
	for _, l := range left {
		if l.ID == versionId {
			t.Error("still queued for the catch-up after its last try")
		}
	}
}

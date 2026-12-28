// Package writer is the resume writer: resumes written as LaTeX-style source or in a form, with the printed page and
// the ATS check beside them as the user types. They stand on their own until the user turns one into a resume for jobs.
package writer

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/printstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumetex"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

type WriterService interface {
	List(ctx context.Context, userId string) (ListResponse, httperror.AppError)
	Create(ctx context.Context, userId string, req CreateRequest) (DetailResponse, httperror.AppError)
	Get(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError)
	Save(ctx context.Context, userId string, id string, req SaveRequest) (SaveResponse, httperror.AppError)
	Copy(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError)
	Delete(ctx context.Context, userId string, id string) httperror.AppError
	Preview(ctx context.Context, userId string, req PreviewRequest) (PreviewResponse, httperror.AppError)
	Reword(ctx context.Context, userId string, req RewordRequest) (RewordResponse, httperror.AppError)
	StartPrint(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError)
	Print(ctx context.Context, userId string, id string, final bool) httperror.AppError
	File(ctx context.Context, userId string, id string) (storage.FileObject, string, httperror.AppError)
	Tex(ctx context.Context, userId string, id string) (string, string, httperror.AppError)
	Use(ctx context.Context, userId string, id string) (UseResponse, httperror.AppError)
}

// Resumes is what the writer needs of the user's resumes.
type Resumes interface {
	Contact(ctx context.Context, userId string) resumedoc.Contact
	StartBuilder(ctx context.Context, userId string, resumeId string) (resume.BuilderResponse, httperror.AppError)
	SkillDemand(ctx context.Context, userId string) ([]ats.Keyword, int, string)
	RewriteDoc(ctx context.Context, userId string, doc resumedoc.Doc, text string, wanted []string,
		known []string) (resumedoc.Doc, []resumedoc.Removed, httperror.AppError)
	RewritesLeft(ctx context.Context, userId string) (int, httperror.AppError)
	ListResumes(ctx context.Context, userId string) (resume.ResumeListResponse, httperror.AppError)
	UploadResume(ctx context.Context, userId string, req resume.UploadResumeRequest) (resume.ResumeResponse, httperror.AppError)
	ReplaceFile(ctx context.Context, userId string, resumeId string, file resume.FileUpload) (resume.ResumeResponse, httperror.AppError)
}

// Printer prints HTML to PDF (the worker's Chrome).
type Printer interface {
	PDF(ctx context.Context, html []byte) ([]byte, error)
}

type demand struct {
	keywords []ats.Keyword
	basis    int
	source   string
	at       time.Time
}

type writerService struct {
	repo     repository.WrittenResumeRepository
	jobQueue queue.JobQueue
	files    storage.FileStorage
	resumes  Resumes
	printer  Printer
	plans    plan.Gate
	settings Settings
	now      func() time.Time

	mu      sync.Mutex
	demands map[string]demand // by user: a preview follows every pause in typing, their jobs change by the hour
}

func NewWriterService(
	repo repository.WrittenResumeRepository, jobQueue queue.JobQueue, files storage.FileStorage, resumes Resumes, printer Printer,
	plans plan.Gate, settings Settings,
) WriterService {
	return &writerService{
		repo: repo, jobQueue: jobQueue, files: files, resumes: resumes, printer: printer, plans: plans, settings: settings, now: time.Now,
		demands: map[string]demand{},
	}
}

//go:embed example.tex
var example string

func (s *writerService) List(ctx context.Context, userId string) (ListResponse, httperror.AppError) {
	rows, err := s.repo.List(ctx, userId, nil)
	if err != nil {
		return ListResponse{}, err
	}
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return ListResponse{}, err
	}
	out := ListResponse{Resumes: make([]Card, 0, len(rows)), Max: access.Limit(featureenum.WRITTEN_RESUMES)}
	for _, w := range rows {
		out.Resumes = append(out.Resumes, s.card(w))
	}

	return out, nil
}

func (s *writerService) card(w entity.WrittenResume) Card {
	c := Card{Id: w.ID, Name: w.Name, Template: w.Template, ResumeId: w.ResumeId, UpdatedAt: w.UpdatedAt}
	if w.Score != nil {
		shown := ats.Report{Score: *w.Score}.Shown(s.settings.Scale).Score
		c.Score = &shown
	}

	return c
}

func (s *writerService) detail(ctx context.Context, w entity.WrittenResume) (DetailResponse, httperror.AppError) {
	left, err := s.resumes.RewritesLeft(ctx, w.UserId)
	if err != nil {
		return DetailResponse{}, err
	}

	return DetailResponse{
		Card: s.card(w), Source: w.Source, Target: w.Target, Revision: w.Revision, RewritesLeft: left,
		PrintState: w.PrintState, PrintRevision: w.PrintRevision,
	}, nil
}

func (s *writerService) Create(ctx context.Context, userId string, req CreateRequest) (DetailResponse, httperror.AppError) {
	name, err := s.checkName(req.Name)
	if err != nil {
		return DetailResponse{}, err
	}

	source := ""
	switch req.Start {
	case StartResume:
		start, err := s.resumes.StartBuilder(ctx, userId, req.ResumeId)
		if err != nil {
			return DetailResponse{}, err
		}
		source = resumetex.Write(start.Contact, start.Doc)
	case StartPaste:
		if strings.TrimSpace(req.Source) == "" {
			return DetailResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgPasteEmpty)
		}
		if err := s.checkSize(req.Source, ""); err != nil {
			return DetailResponse{}, err
		}
		if resumetex.Parse(req.Source).Doc.Empty() {
			return DetailResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgPasteUnread)
		}
		source = req.Source
	default:
		head := resumetex.Write(s.resumes.Contact(ctx, userId), resumedoc.Doc{})
		source = strings.TrimSpace(head) + "\n\n" + example
	}

	return s.create(ctx, entity.WrittenResume{UserId: userId, Name: name, Source: source, Template: resumedoc.Latex})
}

func (s *writerService) create(ctx context.Context, w entity.WrittenResume) (DetailResponse, httperror.AppError) {
	w.ID = entity.NewID()
	score := s.check(ctx, w.UserId, resumetex.Parse(w.Source), w.Target).Score
	w.Score = &score
	access, err := s.plans.Access(ctx, w.UserId)
	if err != nil {
		return DetailResponse{}, err
	}
	limit := access.Limit(featureenum.WRITTEN_RESUMES)
	ok, err := s.repo.Create(ctx, w, limit, nil)
	if err != nil {
		return DetailResponse{}, err
	}
	if !ok {
		return DetailResponse{}, httperror.NewHTTPError(httperror.PAYMENT_REQUIRED, access.FullText(featureenum.WRITTEN_RESUMES))
	}

	return s.Get(ctx, w.UserId, w.ID)
}

func (s *writerService) get(ctx context.Context, userId string, id string) (entity.WrittenResume, httperror.AppError) {
	w, err := s.repo.Get(ctx, userId, id, nil)
	if err != nil {
		return entity.WrittenResume{}, err
	}
	if w == nil {
		return entity.WrittenResume{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNotFound)
	}

	return *w, nil
}

func (s *writerService) Get(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError) {
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return DetailResponse{}, err
	}

	return s.detail(ctx, w)
}

func (s *writerService) checkName(name string) (string, httperror.AppError) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || len([]rune(name)) > s.settings.MaxNameLength {
		return "", httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf(MsgName, s.settings.MaxNameLength))
	}

	return name, nil
}

func (s *writerService) checkSize(source string, target string) httperror.AppError {
	if len(source) > s.settings.MaxSourceBytes {
		return httperror.NewHTTPError(httperror.PAYLOAD_TOO_LARGE, fmt.Sprintf(MsgTooLong, s.settings.MaxSourceBytes>>10)) //nolint:mnd // KB
	}
	if len([]rune(target)) > s.settings.MaxTargetChars {
		return httperror.NewHTTPError(httperror.PAYLOAD_TOO_LARGE, fmt.Sprintf(MsgTargetTooLong, s.settings.MaxTargetChars))
	}

	return nil
}

// sourceOf is a resume sent as source or, from the form, as fields.
func sourceOf(source string, doc *resumedoc.Doc, contact *resumedoc.Contact) string {
	if doc == nil || contact == nil {
		return source
	}

	return resumetex.Write(*contact, *doc)
}

func (s *writerService) Save(ctx context.Context, userId string, id string, req SaveRequest) (SaveResponse, httperror.AppError) {
	name, err := s.checkName(req.Name)
	if err != nil {
		return SaveResponse{}, err
	}
	source := sourceOf(req.Source, req.Doc, req.Contact)
	if err := s.checkSize(source, req.Target); err != nil {
		return SaveResponse{}, err
	}

	report := s.check(ctx, userId, resumetex.Parse(source), req.Target)
	revision, err := s.repo.SaveText(ctx, entity.WrittenResume{
		ID: id, UserId: userId, Name: name, Source: source, Template: req.Template, Target: strings.TrimSpace(req.Target),
		Score: &report.Score, Revision: req.Revision, Editor: req.Editor, EditorSave: req.Save,
	}, nil)
	if err != nil {
		return SaveResponse{}, err
	}
	if revision == 0 {
		if _, err := s.get(ctx, userId, id); err != nil {
			return SaveResponse{}, err
		}
		return SaveResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgOutdated)
	}

	return SaveResponse{Revision: revision, Score: report.Shown(s.settings.Scale).Score, UpdatedAt: s.now()}, nil
}

func (s *writerService) Copy(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError) {
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return DetailResponse{}, err
	}
	const suffix = " (copy)"
	name := []rune(w.Name)
	name = name[:min(len(name), s.settings.MaxNameLength-len(suffix))]

	return s.create(ctx, entity.WrittenResume{
		UserId: userId, Name: string(name) + suffix, Source: w.Source, Template: w.Template, Target: w.Target,
	})
}

func (s *writerService) Delete(ctx context.Context, userId string, id string) httperror.AppError {
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, userId, id, nil); err != nil {
		return err
	}
	if w.PrintKey != nil {
		s.deleteQuietly(ctx, *w.PrintKey)
	}

	return nil
}

func (s *writerService) Preview(ctx context.Context, userId string, req PreviewRequest) (PreviewResponse, httperror.AppError) {
	source := sourceOf(req.Source, req.Doc, req.Contact)
	if err := s.checkSize(source, req.Target); err != nil {
		return PreviewResponse{}, err
	}

	r := resumetex.Parse(source)
	html, err := resumedoc.HTML(r.Doc, r.Contact, req.Template, r.Doc.Order(nil))
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "drawing a written resume failed: %v", err)
		return PreviewResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPreviewFailed)
	}

	return PreviewResponse{
		Source: source, Doc: r.Doc, Contact: r.Contact, Problems: r.Problems, HTML: string(html),
		Report: s.check(ctx, userId, r, req.Target).Shown(s.settings.Scale),
	}, nil
}

// check is the ATS check of a written resume: against the pasted job, or what the user's own jobs ask for.
func (s *writerService) check(ctx context.Context, userId string, r resumetex.Resume, target string) ats.Report {
	doc := r.Doc.Plain()
	sections := doc.Order(nil)
	doc.Headings = doc.PrintedHeadings(sections)
	in := ats.Input{
		Text: resumedoc.PlainText(doc, r.Contact, sections), Doc: &doc, FileName: resume.BuiltFileName(r.Contact.Name, ""),
		ResumeSkills: doc.Skills, Now: s.now(), Layout: pdftext.Layout{Pages: 1}, // one column; the page count shows beside it
	}
	if target = strings.TrimSpace(target); target != "" {
		for _, skill := range skills.Default().Suggest(target, maxTargetSkills) {
			in.Demand = append(in.Demand, ats.Keyword{Skill: skill, Share: 1})
		}
		in.Basis, in.Source = 1, ats.SourceJob
	} else {
		in.Demand, in.Basis, in.Source = s.demandFor(ctx, userId)
	}

	return ats.Check(in)
}

const maxTargetSkills = 20

func (s *writerService) demandFor(ctx context.Context, userId string) ([]ats.Keyword, int, string) {
	now := s.now()
	s.mu.Lock()
	d, ok := s.demands[userId]
	s.mu.Unlock()
	if !ok || now.Sub(d.at) >= s.settings.DemandFor {
		d = demand{at: now}
		d.keywords, d.basis, d.source = s.resumes.SkillDemand(ctx, userId)
		s.mu.Lock()
		maps.DeleteFunc(s.demands, func(_ string, old demand) bool { return now.Sub(old.at) >= s.settings.DemandFor })
		s.demands[userId] = d
		s.mu.Unlock()
	}

	return slices.Clone(d.keywords), d.basis, d.source
}

// Reword has the AI reword the summary and bullets (one of the plan's rewordings; contact details stay here). Lines it
// leaves alone keep their bold parts. Nothing is saved: the user sees the result in the editor first.
func (s *writerService) Reword(ctx context.Context, userId string, req RewordRequest) (RewordResponse, httperror.AppError) {
	if err := s.checkSize(req.Source, req.Target); err != nil {
		return RewordResponse{}, err
	}
	r := resumetex.Parse(req.Source)
	if r.Doc.Empty() {
		return RewordResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgEmpty)
	}

	before := r.Doc.Plain()
	wanted := []string{}
	for _, k := range s.check(ctx, userId, r, req.Target).Keywords {
		if k.Have {
			wanted = append(wanted, k.Skill)
		}
	}
	after, removed, err := s.resumes.RewriteDoc(ctx, userId, before, before.Text(), wanted, nil)
	if err != nil {
		return RewordResponse{}, err
	}

	out, changed := r.Doc.Clone(), 0
	apply := func(into *string, was string, now string) {
		if now != was {
			*into = now
			changed++
		}
	}
	apply(&out.Summary, before.Summary, after.Summary)
	for i := range out.Experience {
		for j := range out.Experience[i].Bullets {
			apply(&out.Experience[i].Bullets[j], before.Experience[i].Bullets[j], after.Experience[i].Bullets[j])
		}
	}
	for i := range out.Projects {
		for j := range out.Projects[i].Bullets {
			apply(&out.Projects[i].Bullets[j], before.Projects[i].Bullets[j], after.Projects[i].Bullets[j])
		}
	}
	left, err := s.resumes.RewritesLeft(ctx, userId)
	if err != nil {
		return RewordResponse{}, err
	}

	return RewordResponse{Source: resumetex.Write(r.Contact, out), Changed: changed, Removed: removed, RewritesLeft: left}, nil
}

// StartPrint has the worker print the saved text, unless its PDF is there already.
func (s *writerService) StartPrint(ctx context.Context, userId string, id string) (DetailResponse, httperror.AppError) {
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return DetailResponse{}, err
	}
	if resumetex.Parse(w.Source).Doc.Empty() {
		return DetailResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgEmpty)
	}
	if w.PrintState != printstateenum.READY || w.PrintRevision != w.Revision {
		if err := s.repo.SetPrintState(ctx, userId, id, printstateenum.PRINTING, nil); err != nil {
			return DetailResponse{}, err
		}
		if err := s.jobQueue.Enqueue(ctx, queue.PrintWrittenArgs{UserId: userId, DocId: id},
			&river.InsertOpts{Queue: queue.QueueUser, MaxAttempts: s.settings.PrintMaxAttempts}, nil); err != nil {
			_ = s.repo.SetPrintState(ctx, userId, id, printstateenum.FAILED, nil)
			return DetailResponse{}, err
		}
		w.PrintState = printstateenum.PRINTING
	}

	return s.detail(ctx, w)
}

// Print runs in the worker: it prints the text as it is now and makes that the resume's PDF.
func (s *writerService) Print(ctx context.Context, userId string, id string, final bool) httperror.AppError {
	log := logger.GetLogger()
	w, err := s.repo.Get(ctx, userId, id, nil)
	if err != nil || w == nil || (w.PrintState == printstateenum.READY && w.PrintRevision == w.Revision) {
		return err // deleted, or an earlier job printed this text
	}
	failed := func(reason string) httperror.AppError {
		if !final {
			log.WarnCtx(ctx, "printing written resume %s failed, will retry: %s", id, reason)
			return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPrintFailed)
		}
		log.ErrorCtx(ctx, "printing written resume %s failed: %s", id, reason)
		return s.repo.SetPrintState(ctx, userId, id, printstateenum.FAILED, nil)
	}

	r := resumetex.Parse(w.Source)
	html, htmlErr := resumedoc.HTML(r.Doc, r.Contact, w.Template, r.Doc.Order(nil))
	if htmlErr != nil {
		return failed(htmlErr.Error())
	}
	pdf, pdfErr := s.printer.PDF(ctx, html)
	if pdfErr != nil {
		return failed(pdfErr.Error())
	}
	key := fmt.Sprintf("written/%s/%s_%s.pdf", userId, id, entity.NewID())
	if err := s.files.Put(ctx, key, contentTypePDF, pdf); err != nil {
		return failed(err.Message)
	}
	ok, err := s.repo.Printed(ctx, userId, id, w.Revision, key, nil)
	if err != nil || !ok {
		s.deleteQuietly(ctx, key) // deleted or printed again meanwhile
		return err
	}
	if w.PrintKey != nil {
		s.deleteQuietly(ctx, *w.PrintKey)
	}

	return nil
}

func (s *writerService) deleteQuietly(ctx context.Context, key string) {
	if err := s.files.Delete(ctx, key); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not delete stored file %s: %s", key, err.Message)
	}
}

// printed is a resume whose PDF shows its text as saved.
func (s *writerService) printed(ctx context.Context, userId string, id string) (entity.WrittenResume, httperror.AppError) {
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return w, err
	}
	if w.PrintState != printstateenum.READY || w.PrintKey == nil || w.PrintRevision != w.Revision {
		return w, httperror.NewHTTPError(httperror.CONFLICT, MsgNotPrinted)
	}

	return w, nil
}

func fileName(w entity.WrittenResume) string {
	return resume.BuiltFileName(resumetex.Parse(w.Source).Contact.Name, w.Name)
}

// File is the printed PDF and its file name.
func (s *writerService) File(ctx context.Context, userId string, id string) (storage.FileObject, string, httperror.AppError) {
	w, err := s.printed(ctx, userId, id)
	if err != nil {
		return storage.FileObject{}, "", err
	}
	file, err := s.files.Get(ctx, *w.PrintKey)

	return file, fileName(w), err
}

// Tex is the resume as a LaTeX file for Overleaf, and its file name.
func (s *writerService) Tex(ctx context.Context, userId string, id string) (string, string, httperror.AppError) {
	if err := s.plans.Need(ctx, userId, featureenum.TEX_FILE); err != nil {
		return "", "", err
	}
	w, err := s.get(ctx, userId, id)
	if err != nil {
		return "", "", err
	}

	return resumetex.Standalone(w.Source), strings.TrimSuffix(fileName(w), ".pdf") + ".tex", nil
}

// Use turns the PDF into one of the user's resumes, or a new version of the one it became before. Like an upload, it
// is a draft until the user confirms it there.
func (s *writerService) Use(ctx context.Context, userId string, id string) (UseResponse, httperror.AppError) {
	w, err := s.printed(ctx, userId, id)
	if err != nil {
		return UseResponse{}, err
	}
	object, err := s.files.Get(ctx, *w.PrintKey)
	if err != nil {
		return UseResponse{}, err
	}
	defer func() { _ = object.Body.Close() }()
	data, readErr := io.ReadAll(object.Body)
	if readErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading the PDF of written resume %s failed: %v", id, readErr)
		return UseResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPrintFailed)
	}
	file := resume.FileUpload{FileName: fileName(w), Data: data}

	if w.ResumeId != nil {
		list, err := s.resumes.ListResumes(ctx, userId)
		if err != nil {
			return UseResponse{}, err
		}
		if slices.ContainsFunc(list.Resumes, func(r resume.ResumeResponse) bool { return r.Id == *w.ResumeId }) {
			r, err := s.resumes.ReplaceFile(ctx, userId, *w.ResumeId, file)
			return UseResponse{ResumeId: r.Id, Replaced: true}, err
		}
	}
	r, err := s.resumes.UploadResume(ctx, userId, resume.UploadResumeRequest{Name: w.Name, RoleTags: []string{}, File: file})
	if err != nil {
		return UseResponse{}, err
	}

	return UseResponse{ResumeId: r.Id}, s.repo.SetResume(ctx, userId, id, r.Id, nil)
}

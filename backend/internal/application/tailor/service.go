// Package tailor makes a resume tailored for one job, on a match waiting for the user's approval. The user reviews
// it and approves the match with it ("Use it and approve"); only then is it printed and sent for that job. Matches
// queued by automatic applying never use one.
package tailor

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// FeatureTailor is the metered name of one tailoring (an AI call).
const FeatureTailor = "resume_tailor"

type TailorService interface {
	Get(ctx context.Context, userId string, matchId string, template string) (TailoredResponse, httperror.AppError)
	Tailor(ctx context.Context, userId string, matchId string) (TailoredResponse, httperror.AppError)
	Discard(ctx context.Context, userId string, matchId string) httperror.AppError
	Approve(ctx context.Context, userId string, matchId string, req ApproveRequest) httperror.AppError
	Preview(ctx context.Context, userId string, matchId string, req EditRequest) (PreviewResponse, httperror.AppError)
	Edit(ctx context.Context, userId string, matchId string, req EditRequest) (TailoredResponse, httperror.AppError)
	File(ctx context.Context, userId string, matchId string) (storage.FileObject, string, httperror.AppError)
	Print(ctx context.Context, userId string, matchId string, final bool) httperror.AppError
}

// AI rewords a resume for one job.
type AI interface {
	HasLLM() bool
	TailorResume(ctx context.Context, doc resumedoc.Doc, job llm.TailorJob) (resumedoc.Rewrite, string, error)
}

// Resumes gives the contact line a printed resume starts with.
type Resumes interface {
	Contact(ctx context.Context, userId string) resumedoc.Contact
}

// Printer prints HTML to PDF (the worker's Chrome).
type Printer interface {
	PDF(ctx context.Context, html []byte) ([]byte, error)
}

type tailorService struct {
	repo     repository.Repository
	jobQueue queue.JobQueue
	files    storage.FileStorage
	ai       AI
	resumes  Resumes
	printer  Printer
	settings Settings
	running  sync.Map // match ids being tailored right now
	now      func() time.Time
}

func NewTailorService(
	repo repository.Repository, jobQueue queue.JobQueue, files storage.FileStorage, ai AI, resumes Resumes, printer Printer,
	settings Settings,
) TailorService {
	return &tailorService{
		repo: repo, jobQueue: jobQueue, files: files, ai: ai, resumes: resumes, printer: printer, settings: settings,
		now: time.Now,
	}
}

// Get returns the match's tailored resume (State "" when there is none), drawn with the given template.
func (s *tailorService) Get(ctx context.Context, userId string, matchId string, template string) (TailoredResponse, httperror.AppError) {
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return TailoredResponse{}, err
	}
	if match.Tailored.Val == nil {
		return TailoredResponse{
			Changes: []string{}, Removed: []resumedoc.Removed{}, NamedBefore: []string{},
			NamedAfter: []string{}, Missing: []string{},
		}, nil // State "": none yet
	}

	return s.response(ctx, userId, *match, template)
}

// Tailor has the AI reword the resume matching picked for this job (one metered call) and stores the fact-checked
// result on the match for the user to review. Only for matches waiting for approval.
func (s *tailorService) Tailor(ctx context.Context, userId string, matchId string) (TailoredResponse, httperror.AppError) {
	log := logger.GetLogger()
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return TailoredResponse{}, err
	}
	if match.Status != matchstatusenum.REVIEW {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgOnlyInReview)
	}
	if s.ai == nil || !s.ai.HasLLM() {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	version, target, known, err := s.inputs(ctx, userId, *match)
	if err != nil {
		return TailoredResponse{}, err
	}

	// one tailoring per match at a time: a second click or tab waits for the first instead of paying twice
	if _, busy := s.running.LoadOrStore(matchId, true); busy {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgAlreadyTailoring)
	}
	defer s.running.Delete(matchId)

	day := s.now().In(s.settings.Location)
	ok, err := s.repo.FeatureUsageRepository.Take(ctx, userId, FeatureTailor, day, s.settings.TailorsPerDay, nil)
	if err != nil {
		return TailoredResponse{}, err
	}
	if !ok {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.TOO_MANY_REQUESTS, fmt.Sprintf(MsgTailorsUsed, s.settings.TailorsPerDay))
	}

	base := version.Structured.Val.Doc
	rw, provider, aiErr := s.ai.TailorResume(ctx, base, target)
	if aiErr != nil {
		log.WarnCtx(ctx, "tailoring for match %s failed: %v", matchId, aiErr)
		if err := s.repo.FeatureUsageRepository.GiveBack(context.WithoutCancel(ctx), userId, FeatureTailor, day, nil); err != nil {
			log.WarnCtx(ctx, "returning a tailoring to user %s failed: %s", userId, err.Message)
		}
		return TailoredResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	doc, removed := resumedoc.Apply(base, *version.ExtractedText, rw, known...)
	doc.Sections = doc.Order(version.FocusExperienceYears)
	doc.Headings = doc.PrintedHeadings(doc.Sections)
	before, after := named(base, target.MustHave, known), named(doc, target.MustHave, known)
	tailored := &entity.TailoredResume{
		BaseVersionId: version.ID,
		Template:      resumedoc.Modern,
		FileName:      resume.BuiltFileName(s.resumes.Contact(ctx, userId).Name, target.Title),
		Doc:           doc,
		Proposed:      doc,
		Changes:       resumedoc.Changes(base, doc),
		Removed:       removed,
		NamedBefore:   before,
		NamedAfter:    after,
		Missing:       missing(target.MustHave, after),
		CreatedAt:     s.now(),
	}
	state := tailorstateenum.PROPOSED
	stored, err := s.repo.UserJobMatchRepository.SetTailored(ctx, userId, matchId, tailored, &state, false, nil)
	if err != nil {
		return TailoredResponse{}, err
	}
	if !stored { // approved or rejected meanwhile
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgOnlyInReview)
	}
	if match.TailoredKey != nil { // a file from an earlier approval that came back to review
		s.deleteQuietly(ctx, *match.TailoredKey)
	}
	log.InfoCtx(ctx, "tailored match %s with %s: %d changes refused by the fact check", matchId, provider, len(removed))

	match.Tailored.Val, match.TailoredState = tailored, &state

	return s.response(ctx, userId, *match, tailored.Template)
}

// Preview draws the edited resume and counts the job's must-have skills it names. Nothing is stored.
func (s *tailorService) Preview(
	ctx context.Context, userId string, matchId string, req EditRequest,
) (PreviewResponse, httperror.AppError) {
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return PreviewResponse{}, err
	}
	_, target, known, err := s.inputs(ctx, userId, *match)
	if err != nil {
		return PreviewResponse{}, err
	}

	doc := req.Doc.Clean()
	html, renderErr := resumedoc.HTML(doc, s.resumes.Contact(ctx, userId), req.Template, doc.Order(nil))
	if renderErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "drawing the tailored resume of match %s failed: %v", matchId, renderErr)
		return PreviewResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPreviewFailed)
	}
	after := named(doc, target.MustHave, known)

	return PreviewResponse{HTML: string(html), NamedAfter: after, Missing: missing(target.MustHave, after)}, nil
}

// Edit stores the user's edits of a tailored resume still waiting for review. The user's own words are not fact
// checked: the check guards against the AI, not against the user.
func (s *tailorService) Edit(ctx context.Context, userId string, matchId string, req EditRequest) (TailoredResponse, httperror.AppError) {
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return TailoredResponse{}, err
	}
	t := match.Tailored.Val
	if t == nil || match.TailoredState == nil || *match.TailoredState != tailorstateenum.PROPOSED {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNoTailored)
	}
	if !req.CreatedAt.Equal(t.CreatedAt) { // edited in a tab showing an older tailoring
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgStaleTailored)
	}
	version, target, known, err := s.inputs(ctx, userId, *match)
	if err != nil {
		return TailoredResponse{}, err
	}
	if t.BaseVersionId != version.ID {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgTailoredOutdated)
	}

	doc := req.Doc.Clean()
	doc.Sections = doc.Order(version.FocusExperienceYears)
	doc.Headings = doc.PrintedHeadings(doc.Sections)
	if doc.Empty() {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgEmptyResume)
	}
	t.Doc = doc
	if slices.Contains(resumedoc.Templates, req.Template) {
		t.Template = req.Template
	}
	t.Changes = resumedoc.Changes(version.Structured.Val.Doc, doc)
	t.NamedAfter = named(doc, target.MustHave, known)
	t.Missing = missing(target.MustHave, t.NamedAfter)

	state := tailorstateenum.PROPOSED
	stored, err := s.repo.UserJobMatchRepository.SetTailored(ctx, userId, matchId, t, &state, true, nil)
	if err != nil {
		return TailoredResponse{}, err
	}
	if !stored {
		return TailoredResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgOnlyInReview)
	}
	match.Tailored.Val = t

	return s.response(ctx, userId, *match, t.Template)
}

// inputs are what a tailoring works from: the match's resume version (read into sections), the job, and the skills
// the user confirmed for that resume (facts as much as what it says).
func (s *tailorService) inputs(
	ctx context.Context, userId string, match entity.UserJobMatch,
) (*entity.ResumeVersion, llm.TailorJob, []string, httperror.AppError) {
	version, err := s.repo.ResumeVersionRepository.GetById(ctx, match.ResumeVersionId, nil)
	if err != nil {
		return nil, llm.TailorJob{}, nil, err
	}
	if version == nil || version.UserId != userId || version.Structured.Val == nil || version.ExtractedText == nil {
		return nil, llm.TailorJob{}, nil, httperror.NewHTTPError(httperror.CONFLICT, MsgResumeNotRead)
	}
	job, err := s.repo.JobRepository.GetById(ctx, match.JobId, nil)
	if err != nil {
		return nil, llm.TailorJob{}, nil, err
	}
	if job == nil {
		return nil, llm.TailorJob{}, nil, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}
	target := llm.TailorJob{Title: job.Title}
	if analysis, err := s.repo.JDAnalysisRepository.GetByHash(ctx, job.JdHash, nil); err == nil && analysis != nil {
		target.MustHave, target.NiceToHave = analysis.MustHaveSkills, analysis.NiceToHaveSkills
	}
	known := []string{}
	if resume, err := s.repo.ResumeRepository.GetById(ctx, userId, match.ResumeId, nil); err == nil && resume != nil {
		known = resume.Skills
	}

	return version, target, known, nil
}

// Discard removes the tailored resume of a match still waiting for review.
func (s *tailorService) Discard(ctx context.Context, userId string, matchId string) httperror.AppError {
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return err
	}
	cleared, err := s.repo.UserJobMatchRepository.SetTailored(ctx, userId, matchId, nil, nil, false, nil)
	if err != nil {
		return err
	}
	if !cleared {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgOnlyInReview)
	}
	if match.TailoredKey != nil {
		s.deleteQuietly(ctx, *match.TailoredKey)
	}

	return nil
}

// Approve sends the match to the apply queue with its tailored resume: the worker prints it, and the match waits
// for the PDF before anything applies. All three steps hold only while the match is still in review.
func (s *tailorService) Approve(ctx context.Context, userId string, matchId string, req ApproveRequest) httperror.AppError {
	match, err := s.match(ctx, userId, matchId)
	if err != nil {
		return err
	}
	t := match.Tailored.Val
	if t == nil || match.TailoredState == nil || *match.TailoredState != tailorstateenum.PROPOSED {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgNoTailored)
	}
	if t.BaseVersionId != match.ResumeVersionId {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgTailoredOutdated)
	}
	if req.CreatedAt != nil && !req.CreatedAt.Equal(t.CreatedAt) {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgStaleTailored)
	}
	if req.Template != "" {
		t.Template = req.Template
	}

	conflict := httperror.NewHTTPError(httperror.CONFLICT, MsgOnlyInReview)
	err = s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		state := tailorstateenum.PROPOSED
		if ok, err := s.repo.UserJobMatchRepository.SetTailored(ctx, userId, matchId, t, &state, true, tx); err != nil || !ok {
			return firstErr(err, conflict)
		}
		reason := MsgApprovedTailored
		ok, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, matchId, []matchstatusenum.MatchStatus{matchstatusenum.REVIEW},
			matchstatusenum.QUEUED, &reason, tx)
		if err != nil || !ok {
			return firstErr(err, conflict)
		}
		ok, err = s.repo.UserJobMatchRepository.SetTailoredState(ctx, userId, matchId, tailorstateenum.PROPOSED,
			tailorstateenum.PRINTING, nil, true, tx)
		if err != nil || !ok {
			return firstErr(err, conflict)
		}
		return s.jobQueue.Enqueue(ctx, queue.RenderTailoredArgs{UserId: userId, MatchId: matchId},
			&river.InsertOpts{Queue: queue.QueueUser, MaxAttempts: s.settings.PrintMaxAttempts}, tx)
	})
	if err != nil {
		return err
	}
	logger.GetLogger().InfoCtx(ctx, "user %s approved match %s with a tailored resume", userId, matchId)

	return nil
}

// Print runs in the worker: it prints an approved tailored resume and makes it the file sent for the match. The
// final failure sends the match back to review (the user chose this resume; nothing else is sent in its place).
func (s *tailorService) Print(ctx context.Context, userId string, matchId string, final bool) httperror.AppError {
	log := logger.GetLogger()
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return err
	}
	if match == nil || match.Tailored.Val == nil || match.TailoredState == nil || *match.TailoredState != tailorstateenum.PRINTING {
		return nil
	}
	if match.Status != matchstatusenum.QUEUED {
		// rejected, stopped or sent back meanwhile: no print; it's a proposal again
		_, err := s.repo.UserJobMatchRepository.SetTailoredState(ctx, userId, matchId, tailorstateenum.PRINTING,
			tailorstateenum.PROPOSED, nil, false, nil)
		return err
	}
	t := match.Tailored.Val

	html, renderErr := resumedoc.HTML(t.Doc, s.resumes.Contact(ctx, userId), t.Template, t.Doc.Order(nil))
	if renderErr != nil {
		return s.printFailed(ctx, userId, matchId, renderErr.Error(), true)
	}
	if s.printer == nil {
		return s.printFailed(ctx, userId, matchId, "no browser to print with", true)
	}
	pdf, printErr := s.printer.PDF(ctx, html)
	if printErr != nil {
		return s.printFailed(ctx, userId, matchId, printErr.Error(), final)
	}
	key := fmt.Sprintf("tailored/%s/%s_%s.pdf", userId, matchId, entity.NewID())
	if err := s.files.Put(ctx, key, "application/pdf", pdf); err != nil {
		return s.printFailed(ctx, userId, matchId, err.Message, final)
	}

	ok, err := s.repo.UserJobMatchRepository.SetTailoredState(ctx, userId, matchId, tailorstateenum.PRINTING,
		tailorstateenum.READY, &key, true, nil)
	if err != nil || !ok {
		s.deleteQuietly(ctx, key) // the match changed meanwhile: the file has no use
		return err
	}
	log.InfoCtx(ctx, "printed the tailored resume of match %s (%d bytes)", matchId, len(pdf))

	return nil
}

func (s *tailorService) printFailed(ctx context.Context, userId string, matchId string, reason string, final bool) httperror.AppError {
	log := logger.GetLogger()
	if !final {
		log.WarnCtx(ctx, "printing the tailored resume of match %s failed, will retry: %s", matchId, reason)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPrintFailed)
	}

	log.ErrorCtx(ctx, "printing the tailored resume of match %s failed: %s", matchId, reason)
	ok, err := s.repo.UserJobMatchRepository.SetTailoredState(ctx, userId, matchId, tailorstateenum.PRINTING,
		tailorstateenum.FAILED, nil, false, nil)
	if err != nil || !ok {
		return err
	}
	back := MsgPrintFailed
	_, err = s.repo.UserJobMatchRepository.UpdateStatus(ctx, matchId, []matchstatusenum.MatchStatus{matchstatusenum.QUEUED},
		matchstatusenum.REVIEW, &back, nil)

	return err
}

func (s *tailorService) match(ctx context.Context, userId string, matchId string) (*entity.UserJobMatch, httperror.AppError) {
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return nil, err
	}
	if match == nil {
		return nil, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	return match, nil
}

func (s *tailorService) response(
	ctx context.Context, userId string, match entity.UserJobMatch, template string,
) (TailoredResponse, httperror.AppError) {
	t := match.Tailored.Val
	if !slices.Contains(resumedoc.Templates, template) {
		template = t.Template
	}
	html, err := resumedoc.HTML(t.Doc, s.resumes.Contact(ctx, userId), template, t.Doc.Order(nil))
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "drawing the tailored resume of match %s failed: %v", match.ID, err)
		return TailoredResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPreviewFailed)
	}
	used, appErr := s.repo.FeatureUsageRepository.Used(ctx, userId, FeatureTailor, s.now().In(s.settings.Location), nil)
	if appErr != nil {
		return TailoredResponse{}, appErr
	}

	state := ""
	if match.TailoredState != nil {
		state = string(*match.TailoredState)
	}

	original := resumedoc.Doc{}
	if v, err := s.repo.ResumeVersionRepository.GetById(ctx, t.BaseVersionId, nil); err == nil && v != nil &&
		v.UserId == userId && v.Structured.Val != nil {
		original = v.Structured.Val.Doc.Clone()
		original.NormalizeDates()
	}

	return TailoredResponse{
		State: state, Template: t.Template, Changes: t.Changes, Removed: t.Removed, NamedBefore: t.NamedBefore,
		NamedAfter: t.NamedAfter, Missing: t.Missing, Outdated: t.BaseVersionId != match.ResumeVersionId,
		Doc: t.Doc, Proposed: proposed(t), Original: original,
		HTML: string(html), TailorsLeft: max(0, s.settings.TailorsPerDay-used), CreatedAt: t.CreatedAt,
	}, nil
}

func (s *tailorService) deleteQuietly(ctx context.Context, key string) {
	if err := s.files.Delete(ctx, key); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not delete stored file %s: %s", key, err.Message)
	}
}

// named are the job's must-have skills the resume shows (named, confirmed by the user, or implied by one of them).
func named(doc resumedoc.Doc, mustHave []string, known []string) []string {
	dict := skills.Default()
	have := map[string]bool{}
	list := append(append(append([]string{}, doc.Skills...), known...), dict.Suggest(doc.Text(), 0)...)
	for i, sk := range list {
		list[i] = dict.Normalize(sk)
	}
	for _, sk := range skills.WithImplied(list) {
		have[strings.ToLower(sk)] = true
	}

	out := []string{}
	for _, m := range mustHave {
		if have[strings.ToLower(dict.Normalize(m))] {
			out = append(out, m)
		}
	}

	return out
}

func missing(mustHave []string, named []string) []string {
	have := map[string]bool{}
	for _, n := range named {
		have[n] = true
	}
	out := []string{}
	for _, m := range mustHave {
		if !have[m] {
			out = append(out, m)
		}
	}

	return out
}

func firstErr(err httperror.AppError, fallback httperror.AppError) httperror.AppError {
	if err != nil {
		return err
	}

	return fallback
}

// proposed is the AI's own version (one made before it was kept apart has only the current version).
func proposed(t *entity.TailoredResume) resumedoc.Doc {
	if t.Proposed.Empty() {
		return t.Doc
	}

	return t.Proposed
}

// File is the printed tailored resume and its file name.
func (s *tailorService) File(ctx context.Context, userId string, matchId string) (storage.FileObject, string, httperror.AppError) {
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, matchId, nil)
	if err != nil {
		return storage.FileObject{}, "", err
	}
	if match == nil {
		return storage.FileObject{}, "", httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}
	key, name, ok := match.TailoredFile()
	if !ok {
		return storage.FileObject{}, "", httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoTailored)
	}
	file, err := s.files.Get(ctx, key)

	return file, name, err
}

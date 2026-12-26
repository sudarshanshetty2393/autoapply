package resume

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// FeatureRewrite is the metered name of the builder's AI rewrite.
const FeatureRewrite = "resume_rewrite"

// The builder works from the resume version in use: its AI reading into sections is the starting point, and its
// ATS report gives the keywords. Nothing is stored until the user saves; a save becomes a draft version that the
// worker prints to PDF (RenderVersion), and the user confirms it like an upload.

// StartBuilder returns the resume in use as the builder's starting point: its own words, dates written one way.
func (s *resumeService) StartBuilder(ctx context.Context, userId string, resumeId string) (BuilderResponse, httperror.AppError) {
	_, base, err := s.builderBase(ctx, userId, resumeId)
	if err != nil {
		return BuilderResponse{}, err
	}

	doc := base.Structured.Val.Doc.Clone()
	doc.NormalizeDates()

	return s.builderResponse(ctx, userId, base.ID, doc, []resumedoc.Removed{})
}

// RewriteForBuilder has the AI reword the resume in use (one metered call), keeping only what the fact check allows.
func (s *resumeService) RewriteForBuilder(ctx context.Context, userId string, resumeId string) (BuilderResponse, httperror.AppError) {
	resume, base, err := s.builderBase(ctx, userId, resumeId)
	if err != nil {
		return BuilderResponse{}, err
	}
	out, removed, err := s.RewriteDoc(ctx, userId, base.Structured.Val.Doc, *base.ExtractedText, wantedSkills(base.Ats.Val), resume.Skills)
	if err != nil {
		return BuilderResponse{}, err
	}

	return s.builderResponse(ctx, userId, base.ID, out, removed)
}

// RewriteDoc has the AI reword a resume (one of the day's metered rewrites), keeping only what the fact check allows.
// text is the whole resume as written, wanted the skills employers ask for that it has, known the confirmed ones.
func (s *resumeService) RewriteDoc(
	ctx context.Context, userId string, doc resumedoc.Doc, text string, wanted []string, known []string,
) (resumedoc.Doc, []resumedoc.Removed, httperror.AppError) {
	log := logger.GetLogger()
	if s.embedder == nil || !s.embedder.HasLLM() {
		return doc, nil, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	day := s.now().In(s.settings.Location)
	limit := s.settings.Builder.RewritesPerDay
	ok, err := s.usage.Take(ctx, userId, FeatureRewrite, day, limit, nil)
	if err != nil {
		return doc, nil, err
	}
	if !ok {
		return doc, nil, httperror.NewHTTPError(httperror.TOO_MANY_REQUESTS, fmt.Sprintf(MsgRewritesUsed, limit))
	}

	rw, provider, aiErr := s.embedder.RewriteResume(ctx, doc, wanted)
	if aiErr != nil {
		log.WarnCtx(ctx, "rewriting a resume of user %s failed: %v", userId, aiErr)
		// given back even when the user left the page (which may be why the call failed)
		if err := s.usage.GiveBack(context.WithoutCancel(ctx), userId, FeatureRewrite, day, nil); err != nil {
			log.WarnCtx(ctx, "returning a rewrite to user %s failed: %s", userId, err.Message)
		}
		return doc, nil, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	out, removed := resumedoc.Apply(doc, text, rw, known...)
	log.InfoCtx(ctx, "reworded a resume of user %s with %s: %d changes refused by the fact check", userId, provider, len(removed))

	return out, removed, nil
}

// RewritesLeft is how many of today's AI rewrites the user has left.
func (s *resumeService) RewritesLeft(ctx context.Context, userId string) (int, httperror.AppError) {
	used, err := s.usage.Used(ctx, userId, FeatureRewrite, s.now().In(s.settings.Location), nil)

	return max(0, s.settings.Builder.RewritesPerDay-used), err
}

// PreviewBuilder scores the edited resume and renders it as HTML, while the user edits. No AI, no PDF, no storage.
func (s *resumeService) PreviewBuilder(
	ctx context.Context, userId string, resumeId string, req BuilderDocRequest,
) (BuilderPreviewResponse, httperror.AppError) {
	_, base, err := s.builderBase(ctx, userId, resumeId)
	if err != nil {
		return BuilderPreviewResponse{}, err
	}

	doc := req.Doc.Clean()
	contact := s.contact(ctx, userId)
	sections := doc.Order(base.FocusExperienceYears)
	doc.Headings = doc.PrintedHeadings(sections)
	html, renderErr := resumedoc.HTML(doc, contact, req.Template, sections)
	if renderErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "rendering the builder preview failed: %v", renderErr)
		return BuilderPreviewResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgPreviewFailed)
	}

	in := ats.Input{
		Text: resumedoc.PlainText(doc, contact, sections), Doc: &doc, FileName: BuiltFileName(contact.Name, ""),
		ExperienceYears: base.FocusExperienceYears, ResumeSkills: doc.Skills, Now: s.now(),
		Layout: pdftext.Layout{Pages: 1}, // the templates are one column; the page count is known once printed
	}
	// the keywords of the resume in use: no database work on every keystroke
	if r := base.Ats.Val; r != nil {
		in.Demand, in.Basis, in.Source = r.Keywords, r.Basis, r.Source
	}

	return BuilderPreviewResponse{Report: ats.Check(in).Shown(s.settings.Ats.Scale), HTML: string(html)}, nil
}

// SaveBuilder stores the edited resume as the resume's draft version (replacing an older draft) and has the worker
// print it. It's allowed while the resume is locked: nothing changes until the user confirms the draft.
func (s *resumeService) SaveBuilder(
	ctx context.Context, userId string, resumeId string, req BuilderDocRequest,
) (ResumeResponse, httperror.AppError) {
	resume, base, err := s.builderBase(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}
	if req.BaseVersionId != "" && req.BaseVersionId != base.ID {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgBuilderOutdated)
	}

	doc := req.Doc.Clean()
	doc.NormalizeDates()
	doc.Headings = doc.PrintedHeadings(doc.Order(base.FocusExperienceYears))
	if doc.Empty() {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgBuilderEmpty)
	}
	body, _ := json.Marshal(doc)
	fileName := BuiltFileName(s.contact(ctx, userId).Name, resume.Name)

	var replaced *entity.ResumeVersion
	versionId := entity.NewID()
	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		// decided under the resume's row lock: a confirm or another save can't slip in between
		if err := s.relock(ctx, &resume, tx); err != nil {
			return err
		}
		if resume.CurrentVersionId == nil || *resume.CurrentVersionId != base.ID {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgBuilderOutdated)
		}

		versionNo := 0
		if resume.DraftVersionId != nil {
			old, err := s.versionRepo.GetById(ctx, *resume.DraftVersionId, tx)
			if err != nil {
				return err
			}
			if old != nil {
				replaced, versionNo = old, old.VersionNo
				if err := s.versionRepo.HardDelete(ctx, old.ID, tx); err != nil {
					return err
				}
			}
		}
		if versionNo == 0 {
			maxNo, err := s.versionRepo.MaxVersionNo(ctx, resume.ID, tx)
			if err != nil {
				return err
			}
			versionNo = maxNo + 1
		}

		version := entity.ResumeVersion{
			BaseModel:        entity.BaseModel{ID: versionId},
			ResumeId:         resume.ID,
			UserId:           userId,
			VersionNo:        versionNo,
			StorageKey:       StorageKey(userId, resume.ID, versionNo, versionId),
			FileName:         fileName,
			ContentType:      ContentTypePDF,
			Sha256:           checksum(body), // the file's own once printed
			Status:           versionstatusenum.DRAFT,
			ExtractionStatus: extractionstatusenum.PENDING,
			SuggestedSkills:  doc.Skills,
			Structured:       entity.JSON[entity.ResumeStructured]{Val: &entity.ResumeStructured{Doc: doc, Typos: []ats.Typo{}}},
			// the same person and work as the version in use: its reading carries over, so no AI call is needed
			FocusRole: base.FocusRole, FocusStack: base.FocusStack, FocusDomains: base.FocusDomains,
			FocusSummary: base.FocusSummary, FocusExperienceYears: base.FocusExperienceYears,
			FocusGraduationYear: base.FocusGraduationYear, FocusAt: base.FocusAt, FocusEdited: base.FocusEdited,
		}
		if _, err := s.versionRepo.Save(ctx, version, tx); err != nil {
			return err
		}
		resume.DraftVersionId = &versionId
		if _, err := s.resumeRepo.Save(ctx, resume, tx); err != nil {
			return err
		}
		return s.jobQueue.Enqueue(ctx, queue.RenderResumeArgs{VersionId: versionId, Template: templateOf(req.Template)},
			&river.InsertOpts{Queue: queue.QueueUser, MaxAttempts: s.settings.ExtractMaxAttempts}, tx)
	})
	if err != nil {
		return ResumeResponse{}, err
	}

	// the replaced draft was never used anywhere, so its file can go (if it was printed at all)
	if replaced != nil {
		s.deleteFileQuietly(ctx, replaced.StorageKey)
	}
	logger.GetLogger().InfoCtx(ctx, "user %s built draft %s for resume %s", userId, versionId, resume.ID)

	return s.reload(ctx, userId, resume.ID)
}

// RenderVersion runs in the worker: it prints a built draft to PDF, stores it, reads it back like an upload and runs
// the ATS check on the real file. An error asks River to retry; the final failure marks the draft FAILED.
func (s *resumeService) RenderVersion(ctx context.Context, versionId string, template string, final bool) httperror.AppError {
	version, err := s.versionRepo.GetById(ctx, versionId, nil)
	if err != nil {
		return err
	}
	// replaced by a newer draft, or confirmed and read meanwhile: nothing to print
	if version == nil || version.Status != versionstatusenum.DRAFT || version.Structured.Val == nil ||
		version.ExtractionStatus != extractionstatusenum.PENDING {
		return nil
	}
	if s.printer == nil {
		return s.renderFailed(ctx, *version, "no browser to print with", true)
	}

	doc := version.Structured.Val.Doc
	html, renderErr := resumedoc.HTML(doc, s.contact(ctx, version.UserId), template, doc.Order(version.FocusExperienceYears))
	if renderErr != nil {
		return s.renderFailed(ctx, *version, renderErr.Error(), true)
	}
	pdf, printErr := s.printer.PDF(ctx, html)
	if printErr != nil {
		return s.renderFailed(ctx, *version, printErr.Error(), final)
	}
	if int64(len(pdf)) > s.settings.MaxFileSizeBytes {
		return s.renderFailed(ctx, *version, "the printed PDF is too large", true)
	}
	text, exErr := s.extractor.Extract(ctx, pdf)
	if exErr != nil {
		return s.renderFailed(ctx, *version, exErr.Error(), final)
	}
	if err := s.fileStorage.Put(ctx, version.StorageKey, ContentTypePDF, pdf); err != nil {
		return s.renderFailed(ctx, *version, err.Message, final)
	}

	now := s.now()
	version.SizeBytes, version.Sha256 = int64(len(pdf)), checksum(pdf)
	version.ExtractedText, version.ExtractedAt = &text, &now
	version.ExtractionStatus, version.ExtractionError = extractionstatusenum.DONE, nil
	s.checkAts(ctx, version, pdf) // the sections are stored already: no AI call

	// stored only if it is still the same pending draft; replaced or deleted meanwhile, its file goes
	kept, err := s.versionRepo.FinishRender(ctx, *version, nil)
	if err != nil {
		return err
	}
	if !kept {
		s.deleteFileQuietly(ctx, version.StorageKey)
		logger.GetLogger().InfoCtx(ctx, "built resume version %s changed while printing; its file was removed", version.ID)
		return nil
	}
	logger.GetLogger().InfoCtx(ctx, "printed built resume version %s (%d bytes)", version.ID, len(pdf))

	return nil
}

func (s *resumeService) renderFailed(ctx context.Context, version entity.ResumeVersion, reason string, final bool) httperror.AppError {
	log := logger.GetLogger()
	if !final {
		log.WarnCtx(ctx, "printing resume version %s failed, will retry: %s", version.ID, reason)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgRenderFailed)
	}

	message := MsgRenderFailed
	version.ExtractionStatus, version.ExtractionError = extractionstatusenum.FAILED, &message
	if _, err := s.versionRepo.FinishRender(ctx, version, nil); err != nil {
		return err
	}
	log.ErrorCtx(ctx, "printing resume version %s failed: %s", version.ID, reason)

	return nil
}

// builderBase is the user's confirmed resume and its version in use, which must have been read into sections.
func (s *resumeService) builderBase(
	ctx context.Context, userId string, resumeId string,
) (entity.Resume, *entity.ResumeVersion, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return entity.Resume{}, nil, err
	}
	if resume.State != resumestateenum.CONFIRMED || resume.CurrentVersionId == nil {
		return entity.Resume{}, nil, httperror.NewHTTPError(httperror.CONFLICT, MsgConfirmFirst)
	}
	version, err := s.versionRepo.GetById(ctx, *resume.CurrentVersionId, nil)
	if err != nil {
		return entity.Resume{}, nil, err
	}
	if version == nil || version.UserId != userId {
		return entity.Resume{}, nil, httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
	}
	if version.Structured.Val == nil || version.ExtractedText == nil {
		return entity.Resume{}, nil, httperror.NewHTTPError(httperror.CONFLICT, MsgBuilderNotReady)
	}

	return resume, version, nil
}

func (s *resumeService) builderResponse(
	ctx context.Context, userId string, baseId string, doc resumedoc.Doc, removed []resumedoc.Removed,
) (BuilderResponse, httperror.AppError) {
	left, err := s.RewritesLeft(ctx, userId)
	if err != nil {
		return BuilderResponse{}, err
	}

	return BuilderResponse{
		BaseVersionId: baseId, Doc: doc, Removed: removed, Contact: s.contact(ctx, userId), Templates: resumedoc.Templates,
		RewritesLeft: left,
	}, nil
}

var linkPrefix = regexp.MustCompile(`(?i)^(https?://)?(www\.)?`)

// contact is the header of a built resume, from the profile (and the account when the profile is empty).
// Contact is the header of a resume printed for the user (builder and tailoring).
func (s *resumeService) Contact(ctx context.Context, userId string) resumedoc.Contact {
	return s.contact(ctx, userId)
}

func (s *resumeService) contact(ctx context.Context, userId string) resumedoc.Contact {
	c := resumedoc.Contact{Links: []string{}}
	if user, err := s.userRepo.GetById(ctx, userId, nil); err == nil && user != nil {
		c.Email = user.Email
		if user.Name != nil {
			c.Name = *user.Name
		}
	}
	if s.profileRepo == nil {
		return c
	}
	p, err := s.profileRepo.GetByUserId(ctx, userId, nil)
	if err != nil || p == nil {
		return c
	}

	set := func(dst *string, v *string) {
		if v != nil && strings.TrimSpace(*v) != "" {
			*dst = strings.TrimSpace(*v)
		}
	}
	set(&c.Name, p.FullName)
	set(&c.Email, p.ContactEmail)
	set(&c.Location, p.CurrentCity)
	if p.PhoneNumber != nil && strings.TrimSpace(*p.PhoneNumber) != "" {
		code := ""
		set(&code, p.PhoneCountryCode)
		c.Phone = strings.TrimSpace(code + " " + strings.TrimSpace(*p.PhoneNumber))
	}
	for _, link := range []*string{p.LinkedinURL, p.GithubURL, p.PortfolioURL} {
		if link != nil {
			if l := strings.TrimRight(linkPrefix.ReplaceAllString(strings.TrimSpace(*link), ""), "/"); l != "" {
				c.Links = append(c.Links, l)
			}
		}
	}

	return c
}

// wantedSkills are the skills the user's jobs ask for that the resume already shows somewhere: the rewrite may
// name them where they were used, never add others.
func wantedSkills(report *ats.Report) []string {
	out := []string{}
	if report == nil {
		return out
	}
	for _, k := range report.Keywords {
		if k.Have {
			out = append(out, k.Skill)
		}
	}

	return out
}

var unsafeName = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// BuiltFileName names the PDF the way recruiters like it: "Arjun-Mehta-Backend.pdf".
func BuiltFileName(person string, resumeName string) string {
	parts := []string{}
	for _, p := range []string{person, resumeName} {
		if p = strings.Trim(unsafeName.ReplaceAllString(p, "-"), "-"); p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		parts = append(parts, "Resume")
	}

	return cleanFileName(strings.Join(parts, "-") + ".pdf")
}

func templateOf(t string) string {
	if slices.Contains(resumedoc.Templates, t) {
		return t
	}

	return resumedoc.Modern
}

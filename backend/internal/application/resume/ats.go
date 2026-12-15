package resume

import (
	"context"
	"io"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	hoursPerDay = 24
	// skills read per query: twice the shown number, since some are merged as synonyms or fall under the minimum share
	demandOverRead = 2
)

// checkAts reads the resume's layout from the PDF and, if not done yet, its sections (one AI call, contact details
// removed), then runs the ATS check and stores the report on the version. A failed AI reading still stores a report
// without the content part and counts an attempt; DescribeMissing tries again until Ats.MaxTries.
func (s *resumeService) checkAts(ctx context.Context, version *entity.ResumeVersion, pdf []byte) {
	log := logger.GetLogger()
	if version.ExtractedText == nil {
		return
	}

	// without the layout the check still runs on the text (column and margin checks just find nothing)
	layout, err := s.extractor.Layout(ctx, pdf)
	if err != nil {
		log.WarnCtx(ctx, "reading the layout of resume version %s failed: %v", version.ID, err)
		layout = pdftext.Layout{}
	}

	if version.Structured.Val == nil && s.embedder != nil && s.embedder.HasLLM() {
		reading, err := s.embedder.StructureResume(ctx, s.redacted(ctx, version.UserId, *version.ExtractedText))
		if err != nil {
			version.AtsAttempts++
			log.WarnCtx(ctx, "reading the sections of resume version %s failed (try %d): %v", version.ID, version.AtsAttempts, err)
		} else {
			typos := make([]ats.Typo, 0, len(reading.Typos))
			for _, t := range reading.Typos {
				typos = append(typos, ats.Typo{Wrong: t.Wrong, Right: t.Right})
			}
			version.Structured.Val = &entity.ResumeStructured{Doc: reading.Doc, Typos: typos}
		}
	}

	s.score(ctx, version, layout)
}

// score runs the check with the latest keywords and stores the report. It needs no AI and no PDF.
func (s *resumeService) score(ctx context.Context, version *entity.ResumeVersion, layout pdftext.Layout) {
	in := ats.Input{
		Layout:          layout,
		Text:            *version.ExtractedText,
		FileName:        version.FileName,
		ExperienceYears: version.FocusExperienceYears,
		ResumeSkills:    version.SuggestedSkills,
		Now:             s.now(),
	}
	if st := version.Structured.Val; st != nil {
		in.Doc, in.Typos = &st.Doc, st.Typos
	}
	in.Demand, in.Basis, in.Source = s.skillDemand(ctx, version.UserId)

	report := ats.Check(in)
	version.Ats.Val = &report
	version.AtsScore = &report.Score

	logger.GetLogger().InfoCtx(ctx, "resume version %s scored %d for ATS readiness (%d findings, keywords from %d jobs)",
		version.ID, report.Score, len(report.Findings), report.Basis)
}

// skillDemand is how often each skill is a must-have in the user's recent matches, or, with too few matches, in the
// newest open jobs of the kinds of work their searches pick. Skills asked by few jobs are left out.
func (s *resumeService) skillDemand(ctx context.Context, userId string) ([]ats.Keyword, int, string) {
	log := logger.GetLogger()
	cfg := s.settings.Ats
	if s.demand == nil || cfg.Keywords <= 0 {
		return nil, 0, ""
	}

	since := s.now().Add(-time.Duration(cfg.DemandDays) * hoursPerDay * time.Hour)
	rows, total, err := s.demand.ForMatches(ctx, userId, since, cfg.Keywords*demandOverRead, nil)
	if err != nil {
		log.WarnCtx(ctx, "reading skill demand for user %s failed: %v", userId, err.Message)
		return nil, 0, ""
	}
	source := ats.SourceMatches

	if total < cfg.MinMatches && s.searchRepo != nil {
		categories := []string{}
		if searches, err := s.searchRepo.GetAllByUserId(ctx, userId, nil); err == nil {
			for _, sp := range searches {
				categories = append(categories, sp.JobCategories...)
			}
		}
		byKind, kindTotal, err := s.demand.ForCategories(ctx, categories, cfg.CategorySample, cfg.Keywords*demandOverRead, nil)
		if err == nil && kindTotal > total {
			rows, total, source = byKind, kindTotal, ats.SourceSearch
		}
	}
	if total == 0 {
		return nil, 0, ""
	}

	dict := skills.Default()
	seen := map[string]bool{}
	out := []ats.Keyword{}
	for _, r := range rows {
		share := float64(r.Jobs) / float64(total)
		name := dict.Normalize(r.Skill)
		if share < cfg.MinSkillShare || seen[name] || len(out) >= cfg.Keywords {
			continue
		}
		seen[name] = true
		out = append(out, ats.Keyword{Skill: name, Share: share})
	}

	return out, total, source
}

// RecheckAts runs the check again on the stored reading with today's keywords (matches change as jobs arrive).
// It costs no AI call and doesn't open the PDF.
func (s *resumeService) RecheckAts(
	ctx context.Context, userId string, resumeId string, versionId string,
) (VersionResponse, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return VersionResponse{}, err
	}

	version, err := s.versionRepo.GetById(ctx, versionId, nil)
	if err != nil {
		return VersionResponse{}, err
	}
	if version == nil || version.UserId != userId || version.ResumeId != resume.ID {
		return VersionResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
	}
	if version.Ats.Val == nil || version.ExtractedText == nil {
		return VersionResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgAtsNotReady)
	}
	// checked moments ago: the same report (keeps repeated clicks off the database)
	if s.now().Sub(version.Ats.Val.CheckedAt) < s.settings.Ats.RecheckAfter {
		return s.toVersionResponse(*version), nil
	}

	s.score(ctx, version, version.Ats.Val.Layout)
	if _, err := s.versionRepo.Save(ctx, *version, nil); err != nil {
		return VersionResponse{}, err
	}

	return s.toVersionResponse(*version), nil
}

// checkStored is the catch-up for a version read before the ATS check existed or whose AI reading failed: it opens
// the PDF again (one storage read) and runs checkAts.
func (s *resumeService) checkStored(ctx context.Context, version *entity.ResumeVersion) {
	object, err := s.fileStorage.Get(ctx, version.StorageKey)
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "opening resume version %s for the ATS check failed: %s", version.ID, err.Message)
		return
	}
	defer func() { _ = object.Body.Close() }()

	data, readErr := io.ReadAll(io.LimitReader(object.Body, s.settings.MaxFileSizeBytes+1))
	if readErr != nil {
		logger.GetLogger().WarnCtx(ctx, "reading resume version %s for the ATS check failed: %v", version.ID, readErr)
		return
	}

	s.checkAts(ctx, version, data)
}

package resume

import (
	"context"
	"errors"
	"io"

	"github.com/pgvector/pgvector-go"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// ExtractText runs in the worker: storage → pdftotext → text + suggested skills.
// An error asks River to retry; on the final attempt the version is marked FAILED.
// A PDF without text is marked FAILED at once, since retrying cannot help.
func (s *resumeService) ExtractText(ctx context.Context, versionId string, finalAttempt bool) httperror.AppError {
	log := logger.GetLogger()

	version, err := s.versionRepo.GetById(ctx, versionId, nil)
	if err != nil {
		return err
	}

	if version == nil {
		log.WarnCtx(ctx, "resume version %s no longer exists; skipping extraction", versionId)
		return nil
	}

	object, err := s.fileStorage.Get(ctx, version.StorageKey)
	if err != nil {
		return s.extractionFailed(ctx, *version, err.Message, finalAttempt)
	}
	defer func() { _ = object.Body.Close() }()

	data, readErr := io.ReadAll(io.LimitReader(object.Body, s.settings.MaxFileSizeBytes+1))
	if readErr != nil {
		return s.extractionFailed(ctx, *version, readErr.Error(), finalAttempt)
	}

	text, exErr := s.extractor.Extract(ctx, data)
	if errors.Is(exErr, pdftext.ErrNoText) {
		return s.extractionFailed(ctx, *version, MsgNoTextFound, true)
	}
	if exErr != nil {
		return s.extractionFailed(ctx, *version, exErr.Error(), finalAttempt)
	}

	now := s.now()
	version.ExtractedText = &text
	// the dictionary's suggestions until the AI reads the resume (readFocus replaces them); a built version
	// carries its reading over from the version it was built from
	if version.FocusAt == nil {
		version.SuggestedSkills = skills.Default().Suggest(text, s.settings.MaxSkills)
	}
	version.ExtractionStatus = extractionstatusenum.DONE
	version.ExtractionError = nil
	version.ExtractedAt = &now
	version.Embedding = s.embed(ctx, version.ID, s.redacted(ctx, version.UserId, text))
	s.readFocus(ctx, version)
	s.checkAts(ctx, version, data)

	if _, err := s.versionRepo.Save(ctx, *version, nil); err != nil {
		return err
	}

	s.notifyChanged(ctx, version.UserId)

	log.InfoCtx(ctx, "extracted %d characters and %d suggested skills from resume version %s",
		len(text), len(version.SuggestedSkills), version.ID)

	return nil
}

// embed returns the resume text's vector for similarity scoring, or nil when no
// embedding provider is configured or the call fails (scoring then skips similarity).
func (s *resumeService) embed(ctx context.Context, versionId string, text string) *pgvector.Vector {
	if s.embedder == nil || !s.embedder.CanEmbed() {
		return nil
	}

	values, err := s.embedder.Embed(ctx, text)
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "embedding resume version %s failed: %v", versionId, err)
		return nil
	}

	v := pgvector.NewVector(values)

	return &v
}

// extractionFailed records the failure when no retry will follow, and returns an
// error only when River should retry.
func (s *resumeService) extractionFailed(
	ctx context.Context, version entity.ResumeVersion, reason string, final bool,
) httperror.AppError {
	log := logger.GetLogger()

	if !final {
		log.WarnCtx(ctx, "extraction of resume version %s failed, will retry: %s", version.ID, reason)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, MsgExtractionFailure+reason)
	}

	message := reason
	version.ExtractionStatus = extractionstatusenum.FAILED
	version.ExtractionError = &message

	if _, err := s.versionRepo.Save(ctx, version, nil); err != nil {
		return err
	}

	log.ErrorCtx(ctx, "extraction of resume version %s failed: %s", version.ID, reason)

	return nil
}

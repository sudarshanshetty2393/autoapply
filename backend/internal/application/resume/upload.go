package resume

import (
	"bytes"
	"context"
	"fmt"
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
)

// UploadResume stores a new PDF in a free slot as a DRAFT. Nothing is extracted until confirm.
func (s *resumeService) UploadResume(ctx context.Context, userId string, req UploadResumeRequest) (ResumeResponse, httperror.AppError) {
	log := logger.GetLogger()

	name, tags, err := s.validateDetails(req.Name, req.RoleTags)
	if err != nil {
		return ResumeResponse{}, err
	}

	if err := s.checkFile(req.File); err != nil {
		return ResumeResponse{}, err
	}

	// quick check before uploading anything; re-checked under lock below
	if err := s.checkSlots(ctx, userId, nil); err != nil {
		return ResumeResponse{}, err
	}

	resumeId, versionId := entity.NewID(), entity.NewID()
	key := StorageKey(userId, resumeId, 1, versionId)

	if err := s.fileStorage.Put(ctx, key, ContentTypePDF, req.File.Data); err != nil {
		return ResumeResponse{}, err
	}

	resume := entity.Resume{
		BaseModel:      entity.BaseModel{ID: resumeId},
		UserId:         userId,
		Name:           name,
		RoleTags:       tags,
		Skills:         []string{},
		State:          resumestateenum.DRAFT,
		DraftVersionId: &versionId,
	}
	version := s.newVersion(userId, resumeId, versionId, 1, key, req.File)

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.userRepo.LockById(ctx, userId, tx); err != nil {
			return err
		}
		if err := s.checkSlots(ctx, userId, tx); err != nil {
			return err
		}
		if _, err := s.resumeRepo.Save(ctx, resume, tx); err != nil {
			return err
		}
		_, err := s.versionRepo.Save(ctx, version, tx)
		return err
	})
	if err != nil {
		s.deleteFileQuietly(ctx, key)
		return ResumeResponse{}, err
	}

	log.InfoCtx(ctx, "user %s uploaded resume %s (draft v1, %d bytes)", userId, resumeId, len(req.File.Data))

	return s.reload(ctx, userId, resumeId)
}

// ReplaceFile swaps the draft (or, after the lock, starts a new draft version).
// The confirmed version keeps being used until the new draft is confirmed.
func (s *resumeService) ReplaceFile(
	ctx context.Context, userId string, resumeId string, file FileUpload,
) (ResumeResponse, httperror.AppError) {
	log := logger.GetLogger()

	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	if resume.IsLocked(s.now()) {
		return ResumeResponse{}, s.lockedError(resume)
	}

	if err := s.checkFile(file); err != nil {
		return ResumeResponse{}, err
	}

	sum := checksum(file.Data)
	versionNo := 0

	var oldDraft *entity.ResumeVersion

	if resume.DraftVersionId != nil {
		oldDraft, err = s.versionRepo.GetById(ctx, *resume.DraftVersionId, nil)
		if err != nil {
			return ResumeResponse{}, err
		}
	}

	switch {
	case oldDraft != nil:
		if oldDraft.Sha256 == sum {
			return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgIdenticalFile)
		}
		versionNo = oldDraft.VersionNo
	default:
		if resume.CurrentVersionId != nil {
			current, getErr := s.versionRepo.GetById(ctx, *resume.CurrentVersionId, nil)
			if getErr != nil {
				return ResumeResponse{}, getErr
			}
			if current != nil && current.Sha256 == sum {
				return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgIdenticalFile)
			}
		}

		maxNo, maxErr := s.versionRepo.MaxVersionNo(ctx, resume.ID, nil)
		if maxErr != nil {
			return ResumeResponse{}, maxErr
		}
		versionNo = maxNo + 1
	}

	versionId := entity.NewID()
	key := StorageKey(userId, resume.ID, versionNo, versionId)

	if err := s.fileStorage.Put(ctx, key, ContentTypePDF, file.Data); err != nil {
		return ResumeResponse{}, err
	}

	version := s.newVersion(userId, resume.ID, versionId, versionNo, key, file)

	if err := s.storeDraft(ctx, resume, oldDraft, version); err != nil {
		s.deleteFileQuietly(ctx, key)
		return ResumeResponse{}, err
	}

	// the replaced draft was never used anywhere, so its file can go
	if oldDraft != nil {
		s.deleteFileQuietly(ctx, oldDraft.StorageKey)
	}

	log.InfoCtx(ctx, "user %s uploaded draft v%d for resume %s", userId, versionNo, resume.ID)

	return s.reload(ctx, userId, resume.ID)
}

// ConfirmResume makes the draft the version in use, starts text extraction and locks the slot.
func (s *resumeService) ConfirmResume(ctx context.Context, userId string, resumeId string) (ResumeResponse, httperror.AppError) {
	log := logger.GetLogger()
	now := s.now()

	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	if resume.DraftVersionId == nil {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNothingToConfirm)
	}

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		// another request (a builder save, a second tab) may have changed the resume since it was read
		if err := s.relock(ctx, &resume, tx); err != nil {
			return err
		}
		if resume.DraftVersionId == nil {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgNothingToConfirm)
		}
		draft, err := s.versionRepo.GetById(ctx, *resume.DraftVersionId, tx)
		if err != nil {
			return err
		}
		if draft == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgVersionNotFound)
		}
		// a built draft can be used only once its PDF exists
		if draft.Structured.Val != nil && (draft.ExtractionStatus != extractionstatusenum.DONE || draft.SizeBytes == 0) {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgDraftNotPrinted)
		}

		if resume.CurrentVersionId != nil {
			current, err := s.versionRepo.GetById(ctx, *resume.CurrentVersionId, tx)
			if err != nil {
				return err
			}
			if current != nil {
				current.Status = versionstatusenum.SUPERSEDED
				if _, err := s.versionRepo.Save(ctx, *current, tx); err != nil {
					return err
				}
			}
		}

		draft.Status = versionstatusenum.CONFIRMED
		draft.ConfirmedAt = &now
		draft.ExtractionStatus = extractionstatusenum.PENDING
		draft.ExtractionError = nil
		if _, err := s.versionRepo.Save(ctx, *draft, tx); err != nil {
			return err
		}

		firstConfirm := resume.State == resumestateenum.DRAFT
		lockedUntil := now.Add(s.settings.LockDuration)

		resume.CurrentVersionId = &draft.ID
		resume.DraftVersionId = nil
		resume.State = resumestateenum.CONFIRMED
		resume.ConfirmedAt = &now
		resume.LockedUntil = &lockedUntil

		if firstConfirm {
			resume.IsActive = true
			if err := s.makeDefaultIfNone(ctx, &resume, tx); err != nil {
				return err
			}
		}

		if _, err := s.resumeRepo.Save(ctx, resume, tx); err != nil {
			return err
		}

		return s.jobQueue.Enqueue(ctx, queue.ExtractResumeTextArgs{VersionId: draft.ID},
			&river.InsertOpts{Queue: queue.QueueUser, MaxAttempts: s.settings.ExtractMaxAttempts}, tx)
	})
	if err != nil {
		return ResumeResponse{}, err
	}

	log.InfoCtx(ctx, "user %s confirmed resume %s; locked until %s", userId, resume.ID, resume.LockedUntil.Format("2006-01-02 15:04"))

	return s.reload(ctx, userId, resume.ID)
}

func (s *resumeService) makeDefaultIfNone(ctx context.Context, resume *entity.Resume, tx *gorm.DB) httperror.AppError {
	resumes, err := s.resumeRepo.GetAllByUserId(ctx, resume.UserId, tx)
	if err != nil {
		return err
	}

	for _, r := range resumes {
		if r.IsDefault && r.ID != resume.ID {
			return nil
		}
	}

	resume.IsDefault = true

	return nil
}

func (s *resumeService) checkSlots(ctx context.Context, userId string, tx *gorm.DB) httperror.AppError {
	count, err := s.resumeRepo.CountByUserId(ctx, userId, tx)
	if err != nil {
		return err
	}

	if count >= int64(s.settings.MaxResumes) {
		return httperror.NewHTTPError(httperror.CONFLICT,
			fmt.Sprintf("you can have at most %d resumes; delete one first", s.settings.MaxResumes))
	}

	return nil
}

// checkFile enforces the size limit and that the bytes really are a PDF.
func (s *resumeService) checkFile(file FileUpload) httperror.AppError {
	if !s.fileStorage.IsConfigured() {
		return httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "file storage is not configured")
	}

	if len(file.Data) == 0 {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, MsgFileRequired)
	}

	if int64(len(file.Data)) > s.settings.MaxFileSizeBytes {
		return httperror.NewHTTPError(httperror.PAYLOAD_TOO_LARGE,
			fmt.Sprintf("file is larger than %d MB", s.settings.MaxFileSizeBytes/BytesPerMB))
	}

	if !bytes.HasPrefix(file.Data, []byte(pdfMagic)) {
		return httperror.NewHTTPError(httperror.UNSUPPORTED_MEDIA_TYPE, MsgOnlyPDF)
	}

	return nil
}

func (s *resumeService) validateDetails(name string, roleTags []string) (string, []string, httperror.AppError) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > s.settings.MaxNameLength {
		return "", nil, httperror.NewHTTPError(httperror.BAD_REQUEST,
			fmt.Sprintf("name must be 1-%d characters", s.settings.MaxNameLength))
	}

	tags, err := s.cleanList(roleTags, s.settings.MaxRoleTags, MaxRoleTagLength, "role tags")
	if err != nil {
		return "", nil, err
	}

	return name, tags, nil
}

// cleanList trims, drops empties and case-insensitive duplicates, and enforces limits.
func (s *resumeService) cleanList(values []string, maxItems int, maxLength int, label string) ([]string, httperror.AppError) {
	seen := map[string]bool{}
	result := []string{}

	for _, v := range values {
		v = strings.Join(strings.Fields(v), " ")
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		if len([]rune(v)) > maxLength {
			return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf("%s must be at most %d characters each", label, maxLength))
		}
		seen[strings.ToLower(v)] = true
		result = append(result, v)
	}

	if len(result) > maxItems {
		return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf("at most %d %s", maxItems, label))
	}

	return result, nil
}

func (s *resumeService) newVersion(userId, resumeId, versionId string, versionNo int, key string, file FileUpload) entity.ResumeVersion {
	return entity.ResumeVersion{
		BaseModel:        entity.BaseModel{ID: versionId},
		ResumeId:         resumeId,
		UserId:           userId,
		VersionNo:        versionNo,
		StorageKey:       key,
		FileName:         cleanFileName(file.FileName),
		ContentType:      ContentTypePDF,
		SizeBytes:        int64(len(file.Data)),
		Sha256:           checksum(file.Data),
		Status:           versionstatusenum.DRAFT,
		ExtractionStatus: extractionstatusenum.NOT_STARTED,
		SuggestedSkills:  []string{},
	}
}

func (s *resumeService) reload(ctx context.Context, userId string, resumeId string) (ResumeResponse, httperror.AppError) {
	detail, err := s.GetResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	return detail.ResumeResponse, nil
}

func (s *resumeService) deleteFileQuietly(ctx context.Context, key string) {
	if err := s.fileStorage.Delete(ctx, key); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not delete stored file %s: %s", key, err.Message)
	}
}

// storeDraft makes version the resume's draft in place of oldDraft, unless the resume changed since it was read.
func (s *resumeService) storeDraft(
	ctx context.Context, resume entity.Resume, oldDraft *entity.ResumeVersion, version entity.ResumeVersion,
) httperror.AppError {
	draftWas := resume.DraftVersionId

	return s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.relock(ctx, &resume, tx); err != nil {
			return err
		}
		if !sameId(resume.DraftVersionId, draftWas) {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgChangedMeanwhile)
		}
		if oldDraft != nil {
			if err := s.versionRepo.HardDelete(ctx, oldDraft.ID, tx); err != nil {
				return err
			}
		}
		if _, err := s.versionRepo.Save(ctx, version, tx); err != nil {
			return err
		}
		resume.DraftVersionId = &version.ID
		_, err := s.resumeRepo.Save(ctx, resume, tx)
		return err
	})
}

// relock re-reads the resume with a row lock for the rest of the transaction, so the decisions taken on it can't be
// raced by another request.
func (s *resumeService) relock(ctx context.Context, resume *entity.Resume, tx *gorm.DB) httperror.AppError {
	locked, err := s.resumeRepo.LockById(ctx, resume.UserId, resume.ID, tx)
	if err != nil {
		return err
	}
	if locked == nil {
		return httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
	}
	*resume = *locked

	return nil
}

func sameId(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

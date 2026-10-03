package resume

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// UpdateResume changes details. Name and role tags wait for the lock to end;
// active and default need a confirmed resume.
func (s *resumeService) UpdateResume(
	ctx context.Context, userId string, resumeId string, req UpdateResumeRequest,
) (ResumeResponse, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	if err := s.checkUpdateAllowed(resume, req); err != nil {
		return ResumeResponse{}, err
	}

	if err := s.applyDetails(&resume, req); err != nil {
		return ResumeResponse{}, err
	}

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if req.IsDefault != nil && *req.IsDefault && !resume.IsDefault {
			if err := s.resumeRepo.ClearDefault(ctx, userId, tx); err != nil {
				return err
			}
			resume.IsDefault = true
			resume.IsActive = true
		}

		if req.IsActive != nil && !resume.IsDefault {
			resume.IsActive = *req.IsActive
		}

		_, err := s.resumeRepo.Save(ctx, resume, tx)
		return err
	})
	if err != nil {
		return ResumeResponse{}, err
	}

	return s.reload(ctx, userId, resume.ID)
}

func (s *resumeService) checkUpdateAllowed(resume entity.Resume, req UpdateResumeRequest) httperror.AppError {
	if (req.Name != nil || req.RoleTags != nil) && resume.IsLocked(s.now()) {
		return s.lockedError(resume)
	}

	if (req.IsActive != nil || req.IsDefault != nil) && resume.State != resumestateenum.CONFIRMED {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgConfirmFirst)
	}

	turnsOffDefault := req.IsDefault != nil && !*req.IsDefault
	deactivates := req.IsActive != nil && !*req.IsActive

	if resume.IsDefault && (turnsOffDefault || deactivates) {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgChooseOtherDef)
	}

	return nil
}

func (s *resumeService) applyDetails(resume *entity.Resume, req UpdateResumeRequest) httperror.AppError {
	if req.Name == nil && req.RoleTags == nil {
		return nil
	}

	name, tags := resume.Name, []string(resume.RoleTags)
	if req.Name != nil {
		name = *req.Name
	}
	if req.RoleTags != nil {
		tags = *req.RoleTags
	}

	cleanName, cleanTags, err := s.validateDetails(name, tags)
	if err != nil {
		return err
	}

	resume.Name, resume.RoleTags = cleanName, cleanTags

	return nil
}

// ConfirmSkills stores the skill tags the user accepts; only these are used for matching.
func (s *resumeService) ConfirmSkills(
	ctx context.Context, userId string, resumeId string, req ConfirmSkillsRequest,
) (ResumeResponse, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	if resume.State != resumestateenum.CONFIRMED {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgConfirmFirst)
	}

	dict := skills.Default()
	normalized := make([]string, 0, len(req.Skills))
	for _, sk := range req.Skills {
		if strings.TrimSpace(sk) != "" {
			normalized = append(normalized, dict.Normalize(sk))
		}
	}

	cleaned, err := s.cleanList(normalized, s.settings.MaxSkills, MaxSkillLength, "skills")
	if err != nil {
		return ResumeResponse{}, err
	}

	if len(cleaned) == 0 {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, "skills must have at least 1 entry")
	}

	now := s.now()
	resume.Skills = cleaned
	resume.SkillsConfirmedAt = &now

	if _, err := s.resumeRepo.Save(ctx, resume, nil); err != nil {
		return ResumeResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s confirmed %d skills on resume %s", userId, len(cleaned), resume.ID)
	s.notifyChanged(ctx, userId)

	return s.reload(ctx, userId, resume.ID)
}

// DeleteResume removes a draft completely, or soft-deletes a confirmed resume
// (its files stay for history). Locked resumes can't be deleted.
func (s *resumeService) DeleteResume(ctx context.Context, userId string, resumeId string) httperror.AppError {
	log := logger.GetLogger()

	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return err
	}

	if resume.IsLocked(s.now()) {
		return s.lockedError(resume)
	}

	keysToDelete := []string{}

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if resume.State == resumestateenum.DRAFT {
			versions, err := s.versionRepo.GetAllByResumeId(ctx, resume.ID, tx)
			if err != nil {
				return err
			}
			for _, v := range versions {
				keysToDelete = append(keysToDelete, v.StorageKey)
			}
			return s.resumeRepo.HardDelete(ctx, resume.ID, tx)
		}

		if resume.DraftVersionId != nil {
			draft, err := s.versionRepo.GetById(ctx, *resume.DraftVersionId, tx)
			if err != nil {
				return err
			}
			if draft != nil {
				keysToDelete = append(keysToDelete, draft.StorageKey)
				if err := s.versionRepo.HardDelete(ctx, draft.ID, tx); err != nil {
					return err
				}
			}
			resume.DraftVersionId = nil
		}

		wasDefault := resume.IsDefault
		resume.IsDefault = false

		if _, err := s.resumeRepo.Save(ctx, resume, tx); err != nil {
			return err
		}

		if err := s.resumeRepo.SoftDelete(ctx, resume.ID, tx); err != nil {
			return err
		}

		if wasDefault {
			return s.moveDefault(ctx, userId, resume.ID, tx)
		}

		return nil
	})
	if err != nil {
		return err
	}

	for _, key := range keysToDelete {
		s.deleteFileQuietly(ctx, key)
	}

	log.InfoCtx(ctx, "user %s deleted resume %s", userId, resume.ID)
	s.notifyChanged(ctx, userId)

	return nil
}

func (s *resumeService) moveDefault(ctx context.Context, userId string, excludeId string, tx *gorm.DB) httperror.AppError {
	next, err := s.resumeRepo.GetOldestConfirmedActive(ctx, userId, excludeId, tx)
	if err != nil || next == nil {
		return err
	}

	next.IsDefault = true
	_, err = s.resumeRepo.Save(ctx, *next, tx)

	return err
}

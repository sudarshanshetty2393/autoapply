package profile

import (
	"context"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type ProfileService interface {
	GetProfile(ctx context.Context, userId string) (ProfileResponse, httperror.AppError)
	SaveProfile(ctx context.Context, userId string, req ProfileRequest) (ProfileResponse, httperror.AppError)
}

type profileService struct {
	profileRepo repository.ProfileRepository
}

func NewProfileService(profileRepo repository.ProfileRepository) ProfileService {
	return &profileService{
		profileRepo: profileRepo,
	}
}

// GetProfile returns the saved profile, or empty sections with defaults before the first save.
func (s *profileService) GetProfile(ctx context.Context, userId string) (ProfileResponse, httperror.AppError) {
	profile, err := s.profileRepo.GetByUserId(ctx, userId, nil)
	if err != nil {
		return ProfileResponse{}, err
	}

	if profile == nil {
		return toResponse(newProfile(userId)), nil
	}

	return toResponse(*profile), nil
}

func (s *profileService) SaveProfile(ctx context.Context, userId string, req ProfileRequest) (ProfileResponse, httperror.AppError) {
	log := logger.GetLogger()

	profile, err := s.profileRepo.GetByUserId(ctx, userId, nil)
	if err != nil {
		return ProfileResponse{}, err
	}

	if profile == nil {
		created := newProfile(userId)
		profile = &created
	}

	applyRequest(profile, req)

	saved, err := s.profileRepo.Save(ctx, *profile, nil)
	if err != nil {
		return ProfileResponse{}, err
	}

	log.InfoCtx(ctx, "profile saved for user %s", userId)

	return toResponse(saved), nil
}

func newProfile(userId string) entity.Profile {
	return entity.Profile{
		UserId:           userId,
		Ethnicity:        PreferNotToSay,
		DisabilityStatus: PreferNotToSay,
		VeteranStatus:    PreferNotToSay,
	}
}

// Package onboarding reports which first-run setup steps a user has finished.
package onboarding

import (
	"context"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// StatusResponse lists the setup steps. Complete means the three required ones are done;
// Telegram is optional.
type StatusResponse struct {
	Profile       bool `json:"profile"`
	Resume        bool `json:"resume"`
	SearchProfile bool `json:"searchProfile"`
	Telegram      bool `json:"telegram"`
	Complete      bool `json:"complete"`
}

type OnboardingService interface {
	GetStatus(ctx context.Context, userId string) (StatusResponse, httperror.AppError)
}

type onboardingService struct {
	repo repository.Repository
}

func NewOnboardingService(repo repository.Repository) OnboardingService {
	return &onboardingService{repo: repo}
}

func (s *onboardingService) GetStatus(ctx context.Context, userId string) (StatusResponse, httperror.AppError) {
	var (
		resp StatusResponse
		p    common.Parallel
	)

	p.Go(func() httperror.AppError {
		profile, err := s.repo.ProfileRepository.GetByUserId(ctx, userId, nil)
		resp.Profile = profile != nil && filled(profile.FullName) && filled(profile.ContactEmail) && filled(profile.PhoneNumber)
		return err
	})
	p.Go(func() httperror.AppError {
		resumes, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
		resp.Resume = len(resumes) > 0
		return err
	})
	p.Go(func() httperror.AppError {
		searchProfiles, err := s.repo.SearchProfileRepository.GetAllByUserId(ctx, userId, nil)
		resp.SearchProfile = len(searchProfiles) > 0
		return err
	})
	p.Go(func() httperror.AppError {
		alerts, err := s.repo.NotificationSettingsRepository.GetByUserId(ctx, userId, nil)
		resp.Telegram = alerts != nil && alerts.TelegramChatId != nil
		return err
	})
	if err := p.Wait(); err != nil {
		return StatusResponse{}, err
	}

	resp.Complete = resp.Profile && resp.Resume && resp.SearchProfile

	return resp, nil
}

func filled(v *string) bool {
	return v != nil && *v != ""
}

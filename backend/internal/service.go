package internal

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/answer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/profile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/skillyear"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type Services struct {
	HealthService    health.HealthService
	AuthService      auth.AuthService
	AdminService     admin.AdminService
	ProfileService   profile.ProfileService
	AnswerService    answer.AnswerService
	SkillYearService skillyear.SkillYearService
	ResumeService    resume.ResumeService

	AuthSettings   auth.Settings
	ResumeSettings resume.Settings
}

func NewServices(repository repository.Repository, infraServices InfraServices) Services {
	healthService := health.NewHealthService(repository.HealthRepository, infraServices.ServiceName)

	authService := auth.NewAuthService(
		repository.UserRepository,
		repository.InviteRepository,
		repository.SessionRepository,
		repository.Transactor,
		infraServices.GoogleClient,
		infraServices.Cipher,
		infraServices.AuthSettings,
	)

	adminService := admin.NewAdminService(
		repository.UserRepository,
		repository.InviteRepository,
		repository.SessionRepository,
		repository.Transactor,
	)

	profileService := profile.NewProfileService(repository.ProfileRepository)
	answerService := answer.NewAnswerService(repository.AnswerRepository, infraServices.MaxAnswerLength)
	skillYearService := skillyear.NewSkillYearService(repository.SkillYearRepository, repository.Transactor, infraServices.MaxSkillYears)

	resumeService := resume.NewResumeService(
		repository.ResumeRepository,
		repository.ResumeVersionRepository,
		repository.UserRepository,
		repository.Transactor,
		infraServices.FileStorage,
		infraServices.JobQueue,
		infraServices.PdfExtractor,
		infraServices.ResumeSettings,
	)

	return Services{
		HealthService:    healthService,
		AuthService:      authService,
		AdminService:     adminService,
		ProfileService:   profileService,
		AnswerService:    answerService,
		SkillYearService: skillYearService,
		ResumeService:    resumeService,
		AuthSettings:     infraServices.AuthSettings,
		ResumeSettings:   infraServices.ResumeSettings,
	}
}

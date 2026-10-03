package internal

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/answer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/job"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/profile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/searchprofile"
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
	SearchService    searchprofile.SearchProfileService
	ControlService   control.ControlService
	CompanyService   company.CompanyService
	JobService       job.JobService
	MatchingService  matching.MatchingService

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

	// matching listens to crawls, settings and resume changes, so it is built first
	matchingService := matching.NewMatchingService(repository, infraServices.JobQueue, infraServices.LLMRouter, infraServices.MatchingSettings)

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
		infraServices.LLMRouter,
		matchingService,
		infraServices.ResumeSettings,
	)

	searchService := searchprofile.NewSearchProfileService(repository.SearchProfileRepository, matchingService, infraServices.SearchSettings)

	controlService := control.NewControlService(
		repository.UserControlsRepository,
		repository.ResumeRepository,
		repository.ProfileRepository,
		repository.Transactor,
		nil,
		matchingService,
		infraServices.ControlSettings,
	)

	companyService := company.NewCompanyService(
		repository.CompanyRepository,
		repository.JobRepository,
		repository.Transactor,
		infraServices.JobQueue,
		infraServices.SourceRegistry,
		matchingService,
		infraServices.CompanySettings,
	)

	jobService := job.NewJobService(repository.JobRepository, repository.CompanyRepository)

	return Services{
		HealthService:    healthService,
		AuthService:      authService,
		AdminService:     adminService,
		ProfileService:   profileService,
		AnswerService:    answerService,
		SkillYearService: skillYearService,
		ResumeService:    resumeService,
		SearchService:    searchService,
		ControlService:   controlService,
		CompanyService:   companyService,
		JobService:       jobService,
		MatchingService:  matchingService,
		AuthSettings:     infraServices.AuthSettings,
		ResumeSettings:   infraServices.ResumeSettings,
	}
}

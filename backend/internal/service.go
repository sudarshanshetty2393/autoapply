package internal

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/account"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/answer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/dashboard"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/discover"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/extension"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/job"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/maintenance"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/onboarding"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/payment"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/profile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/searchprofile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/site"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/skillyear"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/tailor"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/writer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/browser"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type Services struct {
	HealthService       health.HealthService
	AuthService         auth.AuthService
	AdminService        admin.AdminService
	ProfileService      profile.ProfileService
	AnswerService       answer.AnswerService
	SkillYearService    skillyear.SkillYearService
	ResumeService       resume.ResumeService
	SearchService       searchprofile.SearchProfileService
	ControlService      control.ControlService
	CompanyService      company.CompanyService
	JobService          job.JobService
	MatchingService     matching.MatchingService
	TailorService       tailor.TailorService
	WriterService       writer.WriterService
	ApplyService        apply.ApplyService
	HistoryService      history.HistoryService
	NotificationService notification.NotificationService
	ExtensionService    extension.ExtensionService
	MaintenanceService  maintenance.MaintenanceService
	OnboardingService   onboarding.OnboardingService
	DashboardService    dashboard.DashboardService
	PlanService         plan.PlanService
	PaymentService      payment.PaymentService
	AccountService      account.AccountService

	AuthSettings     auth.Settings
	ResumeSettings   resume.Settings
	TailorSettings   tailor.Settings
	WriterSettings   writer.Settings
	DiscoverService  discover.DiscoverService
	DiscoverSettings discover.Settings
	SiteService      site.SiteService
	ApplyJobTimeout  time.Duration
	CrawlJobTimeout  time.Duration
	RateLimit        config.RateLimitConfig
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

	planService := plan.NewPlanService(repository.PlanRepository, infraServices.JobQueue, infraServices.PlanSettings)

	// matching listens to crawls, settings and resume changes, so it is built first
	matchingService := matching.NewMatchingService(repository, infraServices.JobQueue, infraServices.LLMRouter,
		infraServices.FileStorage, planService, infraServices.MatchingSettings)

	profileService := profile.NewProfileService(repository.ProfileRepository)
	answerService := answer.NewAnswerService(repository.AnswerRepository, infraServices.MaxAnswerLength)
	skillYearService := skillyear.NewSkillYearService(repository.SkillYearRepository, repository.Transactor, infraServices.MaxSkillYears)

	resumeService := newResumeService(repository, infraServices, matchingService, planService)
	tailorService := tailor.NewTailorService(repository, infraServices.JobQueue, infraServices.FileStorage, infraServices.LLMRouter,
		resumeService, browser.PDFPrinter{Pool: infraServices.BrowserPool}, planService, infraServices.TailorSettings)

	discoverService := discover.NewDiscoverService(repository, infraServices.JobQueue, infraServices.LLMRouter, matchingService,
		infraServices.ApplierRegistry, resumeService, infraServices.FileStorage, planService, infraServices.DiscoverSettings)

	searchService := searchprofile.NewSearchProfileService(repository.SearchProfileRepository, matchingService, planService,
		infraServices.SearchSettings)

	controlService := control.NewControlService(
		repository.UserControlsRepository,
		repository.ResumeRepository,
		repository.ProfileRepository,
		repository.Transactor,
		history.NewUsageCounter(repository.ApplicationRepository),
		matchingService,
		infraServices.ControlSettings,
	)

	companyService := company.NewCompanyService(
		repository.CompanyRepository,
		repository.UserCompanyPrefRepository,
		repository.JobRepository,
		repository.Transactor,
		infraServices.JobQueue,
		infraServices.SourceRegistry,
		infraServices.ApplierRegistry,
		matchingService,
		planService,
		infraServices.CompanySettings,
	)

	services := Services{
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
		JobService:       job.NewJobService(repository.JobRepository, repository.CompanyRepository, planService),
		MatchingService:  matchingService,
		TailorService:    tailorService,
		PlanService:      planService,
		AuthSettings:     infraServices.AuthSettings,
		ResumeSettings:   infraServices.ResumeSettings,
		TailorSettings:   infraServices.TailorSettings,
		DiscoverService:  discoverService,
		DiscoverSettings: infraServices.DiscoverSettings,
		SiteService:      site.NewSiteService(repository, infraServices.SiteSettings),
		ApplyJobTimeout:  infraServices.ApplyJobTimeout,
		CrawlJobTimeout:  infraServices.CrawlJobTimeout,
		RateLimit:        infraServices.RateLimit,
	}
	addApplyServices(&services, repository, infraServices, controlService)
	addSupportServices(&services, repository, infraServices)

	return services
}

func newApplyService(
	repository repository.Repository, infraServices InfraServices, controls apply.Controls, recorder apply.Recorder, notifier apply.Notifier,
) apply.ApplyService {
	return apply.NewApplyService(
		repository,
		infraServices.JobQueue,
		controls,
		infraServices.ApplierRegistry,
		infraServices.BrowserPool,
		infraServices.FileStorage,
		infraServices.LLMRouter,
		recorder,
		notifier,
		infraServices.ApplySettings,
		infraServices.MaxAnswerLength,
	)
}

// addSupportServices adds the small services that don't depend on the others.
func addSupportServices(s *Services, repository repository.Repository, infraServices InfraServices) {
	s.WriterSettings = infraServices.WriterSettings
	s.WriterService = writer.NewWriterService(repository.WrittenResumeRepository, infraServices.JobQueue, infraServices.FileStorage,
		s.ResumeService, browser.PDFPrinter{Pool: infraServices.BrowserPool}, s.PlanService, infraServices.WriterSettings)
	s.DashboardService = dashboard.NewDashboardService(repository, s.ControlService, s.PlanService, infraServices.DashboardSettings)
	s.MaintenanceService = maintenance.NewMaintenanceService(repository, infraServices.FileStorage, infraServices.CleanupSettings)
	s.AccountService = account.NewAccountService(repository, infraServices.FileStorage, infraServices.JobQueue)
	s.PaymentService = payment.NewPaymentService(repository, s.PlanService, infraServices.CashfreeClient, s.NotificationService,
		infraServices.PaymentSettings)
	s.OnboardingService = onboarding.NewOnboardingService(repository)
}

// addApplyServices wires applying with the history it records and the alerts it sends.
func addApplyServices(s *Services, repository repository.Repository, infraServices InfraServices, controls control.ControlService) {
	s.HistoryService = history.NewHistoryService(repository, controls, infraServices.FileStorage, infraServices.HistorySettings)
	s.NotificationService = notification.NewNotificationService(
		repository, infraServices.JobQueue, infraServices.TelegramClient, s.PlanService, infraServices.NotifySettings)
	s.ApplyService = newApplyService(repository, infraServices, controls, s.HistoryService, s.NotificationService)
	s.ExtensionService = extension.NewExtensionService(repository, s.PlanService, infraServices.ExtensionSettings)
}

// newResumeService wires resumes with what they read from (storage, PDF tools, AI), match against and print with.
func newResumeService(
	repository repository.Repository, infraServices InfraServices, matchingService matching.MatchingService,
	plans plan.Gate,
) resume.ResumeService {
	return resume.NewResumeService(
		repository.ResumeRepository,
		repository.ResumeVersionRepository,
		repository.UserRepository,
		repository.Transactor,
		infraServices.FileStorage,
		infraServices.JobQueue,
		repository.SkillDemandRepository,
		repository.SearchProfileRepository,
		repository.ProfileRepository,
		plans,
		browser.PDFPrinter{Pool: infraServices.BrowserPool},
		infraServices.PdfExtractor,
		infraServices.LLMRouter,
		matchingService,
		infraServices.ResumeSettings,
	)
}

package repository

import (
	"gorm.io/gorm"
)

type Repository struct {
	Transactor        Transactor
	HealthRepository  HealthRepository
	UserRepository    UserRepository
	InviteRepository  InviteRepository
	SessionRepository SessionRepository

	ProfileRepository       ProfileRepository
	AnswerRepository        AnswerRepository
	SkillYearRepository     SkillYearRepository
	ResumeRepository        ResumeRepository
	ResumeVersionRepository ResumeVersionRepository

	SearchProfileRepository SearchProfileRepository
	UserControlsRepository  UserControlsRepository

	CompanyRepository       CompanyRepository
	JobRepository           JobRepository
	SavedJobRepository      SavedJobRepository
	CompanyFollowRepository CompanyFollowRepository
	ReferralRepository      ReferralRepository
	WrittenResumeRepository WrittenResumeRepository

	JDAnalysisRepository   JDAnalysisRepository
	SalaryBandRepository   SalaryBandRepository
	UserJobMatchRepository UserJobMatchRepository
	FitReviewRepository    FitReviewRepository
	SkillDemandRepository  SkillDemandRepository
	PlanRepository         PlanRepository
	PaymentRepository      PaymentRepository
	AccountRepository      AccountRepository
	CouponRepository       CouponRepository
	SkippedJobRepository   SkippedJobRepository
	PeriodicRunRepository  PeriodicRunRepository

	ApplyAttemptRepository       ApplyAttemptRepository
	ManualApplyRepository        ManualApplyRepository
	UserCompanyPrefRepository    UserCompanyPrefRepository
	UnansweredQuestionRepository UnansweredQuestionRepository

	ApplicationRepository          ApplicationRepository
	ApplicationEventRepository     ApplicationEventRepository
	NotificationSettingsRepository NotificationSettingsRepository
	NotificationRepository         NotificationRepository
	ExtensionTokenRepository       ExtensionTokenRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		Transactor:        NewTransactor(db),
		HealthRepository:  NewHealthRepository(db),
		UserRepository:    NewUserRepository(db),
		InviteRepository:  NewInviteRepository(db),
		SessionRepository: NewSessionRepository(db),

		ProfileRepository:       NewProfileRepository(db),
		AnswerRepository:        NewAnswerRepository(db),
		SkillYearRepository:     NewSkillYearRepository(db),
		ResumeRepository:        NewResumeRepository(db),
		ResumeVersionRepository: NewResumeVersionRepository(db),

		SearchProfileRepository: NewSearchProfileRepository(db),
		UserControlsRepository:  NewUserControlsRepository(db),

		CompanyRepository:       NewCompanyRepository(db),
		JobRepository:           NewJobRepository(db),
		SavedJobRepository:      NewSavedJobRepository(db),
		CompanyFollowRepository: NewCompanyFollowRepository(db),
		ReferralRepository:      NewReferralRepository(db),
		WrittenResumeRepository: NewWrittenResumeRepository(db),

		JDAnalysisRepository:   NewJDAnalysisRepository(db),
		SalaryBandRepository:   NewSalaryBandRepository(db),
		UserJobMatchRepository: NewUserJobMatchRepository(db),
		FitReviewRepository:    NewFitReviewRepository(db),
		SkillDemandRepository:  NewSkillDemandRepository(db),
		PlanRepository:         NewPlanRepository(db),
		PaymentRepository:      NewPaymentRepository(db),
		AccountRepository:      NewAccountRepository(db),
		CouponRepository:       NewCouponRepository(db),
		SkippedJobRepository:   NewSkippedJobRepository(db),
		PeriodicRunRepository:  NewPeriodicRunRepository(db),

		ApplyAttemptRepository:       NewApplyAttemptRepository(db),
		ManualApplyRepository:        NewManualApplyRepository(db),
		UserCompanyPrefRepository:    NewUserCompanyPrefRepository(db),
		UnansweredQuestionRepository: NewUnansweredQuestionRepository(db),

		ApplicationRepository:          NewApplicationRepository(db),
		ApplicationEventRepository:     NewApplicationEventRepository(db),
		NotificationSettingsRepository: NewNotificationSettingsRepository(db),
		NotificationRepository:         NewNotificationRepository(db),
		ExtensionTokenRepository:       NewExtensionTokenRepository(db),
	}
}

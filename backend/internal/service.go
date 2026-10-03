package internal

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type Services struct {
	HealthService health.HealthService
	AuthService   auth.AuthService
	AdminService  admin.AdminService
	AuthSettings  auth.Settings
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

	return Services{
		HealthService: healthService,
		AuthService:   authService,
		AdminService:  adminService,
		AuthSettings:  infraServices.AuthSettings,
	}
}

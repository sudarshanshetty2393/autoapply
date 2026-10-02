package internal

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type Services struct {
	HealthService health.HealthService
}

func NewServices(repository repository.Repository, infraServices InfraServices) Services {
	healthService := health.NewHealthService(repository.HealthRepository, infraServices.ServiceName)

	return Services{
		HealthService: healthService,
	}
}

package health

import (
	"context"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type HealthService interface {
	CheckHealth(ctx context.Context) (HealthResponse, httperror.AppError)
}

type healthService struct {
	healthRepo  repository.HealthRepository
	serviceName string
}

func NewHealthService(healthRepo repository.HealthRepository, serviceName string) HealthService {
	return &healthService{
		healthRepo:  healthRepo,
		serviceName: serviceName,
	}
}

func (s *healthService) CheckHealth(ctx context.Context) (HealthResponse, httperror.AppError) {
	log := logger.GetLogger()

	dbCtx, cancel := context.WithTimeout(ctx, DBCheckTimeout)
	defer cancel()

	if err := s.healthRepo.Ping(dbCtx, nil); err != nil {
		log.ErrorCtx(ctx, "health check failed for %s, error: %s", s.serviceName, err.Message)
		return HealthResponse{}, err
	}

	return HealthResponse{
		Status:   StatusOK,
		Service:  s.serviceName,
		Database: StatusUp,
	}, nil
}

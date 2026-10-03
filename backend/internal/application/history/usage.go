package history

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// UsageCounter counts the bot's applications (dry runs included, user-requested test runs and
// applications finished by hand excluded) for the master switch's daily, hourly and total limits.
type UsageCounter struct {
	applications repository.ApplicationRepository
}

func NewUsageCounter(applications repository.ApplicationRepository) *UsageCounter {
	return &UsageCounter{applications: applications}
}

var countedOrigins = []applicationoriginenum.ApplicationOrigin{applicationoriginenum.AUTO}

func (u *UsageCounter) CountApplicationsSince(ctx context.Context, userId string, since time.Time) (int64, httperror.AppError) {
	return u.applications.CountSince(ctx, userId, countedOrigins, &since, nil)
}

func (u *UsageCounter) CountApplicationsTotal(ctx context.Context, userId string) (int64, httperror.AppError) {
	return u.applications.CountSince(ctx, userId, countedOrigins, nil, nil)
}

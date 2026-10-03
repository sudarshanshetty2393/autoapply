package apply

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// UsageCounter counts finished applications (dry runs included, manual test runs excluded)
// for the master switch's daily, hourly and total limits.
type UsageCounter struct {
	attempts repository.ApplyAttemptRepository
}

func NewUsageCounter(attempts repository.ApplyAttemptRepository) *UsageCounter {
	return &UsageCounter{attempts: attempts}
}

func (u *UsageCounter) CountApplicationsSince(ctx context.Context, userId string, since time.Time) (int64, httperror.AppError) {
	return u.attempts.CountDoneSince(ctx, userId, &since, nil)
}

func (u *UsageCounter) CountApplicationsTotal(ctx context.Context, userId string) (int64, httperror.AppError) {
	return u.attempts.CountDoneSince(ctx, userId, nil, nil)
}

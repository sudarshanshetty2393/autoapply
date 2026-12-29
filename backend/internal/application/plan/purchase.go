package plan

import (
	"context"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const day = 24 * time.Hour

// Why a payment that went through could give nothing. An admin sees it and refunds.
const (
	ProblemBiggerPlan = "the user already has Pro+"
	ProblemUpgraded   = "the upgrade price no longer fits the plan the user has"
	ProblemNoPlan     = "the user has no paid plan to add credits to"
)

// Purchase is something that was paid for.
type Purchase struct {
	UserId    string
	PaymentId string
	Product   productenum.Product
	Kind      productenum.Kind // as offered; Grant says what it became
	Days      int
	Credits   map[featureenum.Feature]int // of a pack
}

// Granted is what a purchase gave.
type Granted struct {
	Kind    productenum.Kind
	EndsAt  *time.Time
	Problem string // it gave nothing, and why
}

// Buyer gives and takes back what was paid for. Both run in the payment's transaction.
type Buyer interface {
	Grant(ctx context.Context, p Purchase, tx *gorm.DB) (Granted, httperror.AppError)
	Revoke(ctx context.Context, p Purchase, tx *gorm.DB) httperror.AppError
}

// paid is the user's plan row when it is a paid plan that still runs.
func paid(st *repository.PlanStanding, now time.Time) bool {
	return st.Plan != nil && now.Before(*st.EndsAt) && *st.Plan != planenum.FREE
}

func (s *planService) lockedStanding(ctx context.Context, userId string, tx *gorm.DB) (*repository.PlanStanding, httperror.AppError) {
	if err := s.repo.Lock(ctx, userId, tx); err != nil {
		return nil, err
	}
	st, err := s.repo.Standing(ctx, userId, tx)
	if err == nil && st == nil {
		err = httperror.NewHTTPError(httperror.NOT_FOUND, MsgUserNotFound)
	}

	return st, err
}

func (s *planService) Grant(ctx context.Context, p Purchase, tx *gorm.DB) (Granted, httperror.AppError) {
	st, err := s.lockedStanding(ctx, p.UserId, tx)
	if err != nil {
		return Granted{}, err
	}
	now := s.now()
	has := paid(st, now)

	if p.Product == productenum.PACK {
		if !has {
			return Granted{Kind: p.Kind, Problem: ProblemNoPlan}, nil
		}
		for f, n := range p.Credits {
			extra := entity.PlanExtra{ID: entity.NewID(), UserId: p.UserId, PaymentId: p.PaymentId, Feature: f, Amount: n, CreatedAt: now}
			if err := s.repo.AddExtra(ctx, extra, tx); err != nil {
				return Granted{}, err
			}
		}
		return Granted{Kind: productenum.CREDITS, EndsAt: st.EndsAt}, nil
	}

	length := time.Duration(p.Days) * day
	bought := planenum.Plan(p.Product)
	row := entity.UserPlan{UserId: p.UserId, Plan: bought, StartsAt: now, EndsAt: now.Add(length)}
	kind := productenum.NEW
	if has {
		row.StartsAt = *st.StartsAt // what was used still counts
		switch {
		case p.Kind == productenum.UPGRADE:
			// priced for the days left then: it can't upgrade twice, or days added since
			if *st.Plan != planenum.PRO || st.EndsAt.Sub(now) > length+day {
				return Granted{Kind: p.Kind, Problem: ProblemUpgraded}, nil
			}
			kind, row.EndsAt = productenum.UPGRADE, *st.EndsAt
		case bought.Index() < st.Plan.Index():
			return Granted{Kind: p.Kind, Problem: ProblemBiggerPlan}, nil
		default:
			kind, row.EndsAt = productenum.RENEW, st.EndsAt.Add(length)
		}
	}
	if err := s.repo.Save(ctx, row, tx); err != nil {
		return Granted{}, err
	}
	// more AI reviews may have become available
	if err := s.jobQueue.Enqueue(ctx, queue.ReviewBestArgs{UserId: p.UserId, Window: now.Unix()},
		&river.InsertOpts{Queue: queue.QueueUser}, tx); err != nil {
		return Granted{}, err
	}

	return Granted{Kind: kind, EndsAt: &row.EndsAt}, nil
}

// Revoke takes back what a refunded purchase gave. Kind is what Grant said it became.
func (s *planService) Revoke(ctx context.Context, p Purchase, tx *gorm.DB) httperror.AppError {
	st, err := s.lockedStanding(ctx, p.UserId, tx)
	if err != nil {
		return err
	}
	if p.Kind == productenum.CREDITS {
		return s.repo.RemoveExtras(ctx, p.PaymentId, tx)
	}
	now := s.now()
	if !paid(st, now) {
		return nil
	}
	row := entity.UserPlan{UserId: p.UserId, Plan: *st.Plan, StartsAt: *st.StartsAt, EndsAt: *st.EndsAt}
	if p.Kind == productenum.UPGRADE {
		row.Plan = planenum.PRO
	} else if row.EndsAt = st.EndsAt.Add(-time.Duration(p.Days) * day); row.EndsAt.Before(now) {
		row.EndsAt = now
	}
	logger.GetLogger().InfoCtx(ctx, "payment %s refunded: user %s has %s until %s", p.PaymentId, p.UserId, row.Plan, row.EndsAt)

	return s.repo.Save(ctx, row, tx)
}

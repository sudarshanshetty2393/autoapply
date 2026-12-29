package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// PlanStanding is what a user's plan is worked out from. Plan and its times are nil when they were never given one.
type PlanStanding struct {
	UserId   string
	Role     roleenum.Role
	Plan     *planenum.Plan
	StartsAt *time.Time
	EndsAt   *time.Time
}

// Credit is one credit to take. Limit -1 is no limit; Tries is how often one credit may be used on the same item (0:
// any number). PerDay (0: none) limits new items since DayStart.
type Credit struct {
	UserId   string
	Feature  featureenum.Feature
	ItemId   string
	Tries    int
	Limit    int
	Since    time.Time
	PerDay   int
	DayStart time.Time
	Now      time.Time
	// ExtraSince: credits of packs added since then are spent when the plan's own are gone; nil: the plan takes none
	ExtraSince *time.Time
}

// EndingPlan is a plan its user should be told about.
type EndingPlan struct {
	UserId string
	Plan   planenum.Plan
	EndsAt time.Time
}

type CreditResult int

const (
	CreditTaken CreditResult = iota
	CreditUsedUp
	CreditDayFull
)

type PlanRepository interface {
	// Standing is one user's role and plan; nil when there is no such user
	Standing(ctx context.Context, userId string, db *gorm.DB) (*PlanStanding, httperror.AppError)
	// Standings is every user's
	Standings(ctx context.Context, db *gorm.DB) ([]PlanStanding, httperror.AppError)
	// Save stores the user's plan in place of the one before
	Save(ctx context.Context, p entity.UserPlan, db *gorm.DB) httperror.AppError
	// Take uses a credit, or another try of the one already spent on the item
	Take(ctx context.Context, c Credit, db *gorm.DB) (CreditResult, httperror.AppError)
	// GiveBack returns the last try on an item, and its credit when that was the only one
	GiveBack(ctx context.Context, userId string, feature featureenum.Feature, itemId string, db *gorm.DB) httperror.AppError
	// Used counts the credits spent since a time, by feature
	Used(ctx context.Context, userId string, since time.Time, db *gorm.DB) (map[featureenum.Feature]int, httperror.AppError)
	// LastTries is how often the newest credit spent on an item was used; 0 when none was
	LastTries(ctx context.Context, userId string, feature featureenum.Feature, itemId string, db *gorm.DB) (int, httperror.AppError)
	// SpentOn says which of the items had a credit of any of the features spent on them, whenever that was
	SpentOn(ctx context.Context, userId string, features []featureenum.Feature, itemIds []string, db *gorm.DB) (
		map[string]bool, httperror.AppError)
	DeleteBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError)
	// Lock keeps others from spending credits or changing the plan of a user until the transaction ends
	Lock(ctx context.Context, userId string, tx *gorm.DB) httperror.AppError
	AddExtra(ctx context.Context, e entity.PlanExtra, db *gorm.DB) httperror.AppError
	RemoveExtras(ctx context.Context, paymentId string, db *gorm.DB) httperror.AppError
	// Extras are the credits of packs added since a time that are left, by feature
	Extras(ctx context.Context, userId string, since time.Time, db *gorm.DB) (map[featureenum.Feature]int, httperror.AppError)
	// Ending marks and returns the paid plans whose users should be told now: once in the first days before the end,
	// once in the last
	Ending(ctx context.Context, now time.Time, first, last time.Duration, db *gorm.DB) ([]EndingPlan, httperror.AppError)
}

type planRepository struct {
	DB *gorm.DB
}

func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepository{DB: db}
}

func (u planRepository) tx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db != nil {
		return db.WithContext(ctx)
	}

	return u.DB.WithContext(ctx)
}

func planErr(ctx context.Context, what string, err error) httperror.AppError {
	if err == nil {
		return nil
	}
	logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", what, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, what+" failed")
}

func (u planRepository) standings(ctx context.Context, db *gorm.DB) *gorm.DB {
	return u.tx(ctx, db).Table("users u").Select("u.id AS user_id, u.role, p.plan, p.starts_at, p.ends_at").
		Joins("LEFT JOIN user_plans p ON p.user_id = u.id AND p.deleted_at IS NULL").Where("u.deleted_at IS NULL")
}

func (u planRepository) Standing(ctx context.Context, userId string, db *gorm.DB) (*PlanStanding, httperror.AppError) {
	var rows []PlanStanding
	err := u.standings(ctx, db).Where("u.id = ?", userId).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, planErr(ctx, "reading the plan", err)
	}

	return &rows[0], nil
}

func (u planRepository) Standings(ctx context.Context, db *gorm.DB) ([]PlanStanding, httperror.AppError) {
	var rows []PlanStanding
	err := u.standings(ctx, db).Scan(&rows).Error

	return rows, planErr(ctx, "reading the plans", err)
}

func (u planRepository) Save(ctx context.Context, p entity.UserPlan, db *gorm.DB) httperror.AppError {
	err := u.tx(ctx, db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"plan", "starts_at", "ends_at", "given_by", "updated_at"}),
	}).Create(&p).Error

	return planErr(ctx, "saving the plan", err)
}

func (u planRepository) Take(ctx context.Context, c Credit, db *gorm.DB) (CreditResult, httperror.AppError) {
	result := CreditTaken
	err := u.tx(ctx, db).Transaction(func(tx *gorm.DB) error {
		// one at a time per user, so two clicks can't share the last credit
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "plan:"+c.UserId).Error; err != nil {
			return err
		}
		var last []entity.PlanUse
		if err := tx.Where("user_id = ? AND item_id = ? AND feature = ?", c.UserId, c.ItemId, c.Feature).
			Order("created_at DESC").Limit(1).Find(&last).Error; err != nil {
			return err
		}
		if len(last) > 0 && c.Tries == 0 {
			return nil
		}
		if len(last) > 0 && last[0].Tries < c.Tries {
			return tx.Model(&last[0]).UpdateColumns(map[string]any{"tries": last[0].Tries + 1, "updated_at": c.Now}).Error
		}

		full := func(limit int, since time.Time) (bool, error) {
			var n int64
			err := tx.Model(&entity.PlanUse{}).
				Where("user_id = ? AND feature = ? AND created_at >= ? AND NOT extra", c.UserId, c.Feature, since).Count(&n).Error
			return n >= int64(limit), err
		}
		extra := false
		if c.Limit >= 0 {
			used, err := full(c.Limit, c.Since)
			if err != nil {
				return err
			}
			if used && c.ExtraSince != nil {
				left, appErr := u.Extras(ctx, c.UserId, *c.ExtraSince, tx)
				if appErr != nil {
					return errors.New(appErr.Message)
				}
				extra = left[c.Feature] > 0
			}
			if used && !extra {
				result = CreditUsedUp
				return nil
			}
		}
		if c.PerDay > 0 {
			if used, err := full(c.PerDay, c.DayStart); err != nil || used {
				result = CreditDayFull
				return err
			}
		}
		use := entity.PlanUse{UserId: c.UserId, Feature: c.Feature, ItemId: c.ItemId, Tries: 1, Extra: extra}
		use.ID, use.CreatedAt, use.UpdatedAt = entity.NewID(), c.Now, c.Now

		return tx.Session(&gorm.Session{SkipHooks: true}).Create(&use).Error // the hook would set its own time
	})

	return result, planErr(ctx, "using a credit", err)
}

func (u planRepository) GiveBack(
	ctx context.Context, userId string, feature featureenum.Feature, itemId string, db *gorm.DB,
) httperror.AppError {
	err := u.tx(ctx, db).Exec(`
		WITH last AS (
			SELECT id, tries FROM plan_uses WHERE user_id = ? AND feature = ? AND item_id = ? ORDER BY created_at DESC LIMIT 1 FOR UPDATE
		), gone AS (
			DELETE FROM plan_uses WHERE id IN (SELECT id FROM last WHERE tries <= 1)
		)
		UPDATE plan_uses SET tries = plan_uses.tries - 1 FROM last WHERE plan_uses.id = last.id AND last.tries > 1`,
		userId, feature, itemId).Error

	return planErr(ctx, "returning a credit", err)
}

func (u planRepository) Used(
	ctx context.Context, userId string, since time.Time, db *gorm.DB,
) (map[featureenum.Feature]int, httperror.AppError) {
	var rows []struct {
		Feature featureenum.Feature
		N       int
	}
	err := u.tx(ctx, db).Model(&entity.PlanUse{}).Select("feature, count(*) AS n").
		Where("user_id = ? AND created_at >= ? AND NOT extra", userId, since).Group("feature").Scan(&rows).Error
	out := make(map[featureenum.Feature]int, len(rows))
	for _, r := range rows {
		out[r.Feature] = r.N
	}

	return out, planErr(ctx, "counting credits", err)
}

func (u planRepository) LastTries(
	ctx context.Context, userId string, feature featureenum.Feature, itemId string, db *gorm.DB,
) (int, httperror.AppError) {
	var tries []int
	err := u.tx(ctx, db).Model(&entity.PlanUse{}).Where("user_id = ? AND item_id = ? AND feature = ?", userId, itemId, feature).
		Order("created_at DESC").Limit(1).Pluck("tries", &tries).Error
	if len(tries) == 0 {
		return 0, planErr(ctx, "reading a credit", err)
	}

	return tries[0], nil
}

func (u planRepository) SpentOn(
	ctx context.Context, userId string, features []featureenum.Feature, itemIds []string, db *gorm.DB,
) (map[string]bool, httperror.AppError) {
	out := map[string]bool{}
	if len(itemIds) == 0 {
		return out, nil
	}
	var ids []string
	err := u.tx(ctx, db).Model(&entity.PlanUse{}).Distinct("item_id").
		Where("user_id = ? AND item_id IN ? AND feature IN ?", userId, itemIds, features).Pluck("item_id", &ids).Error
	for _, id := range ids {
		out[id] = true
	}

	return out, planErr(ctx, "reading opened jobs", err)
}

func (u planRepository) DeleteBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError) {
	res := u.tx(ctx, db).Unscoped().Where("created_at < ? AND NOT extra", before).Delete(&entity.PlanUse{})

	return res.RowsAffected, planErr(ctx, "deleting old credits", res.Error)
}

func (u planRepository) Lock(ctx context.Context, userId string, tx *gorm.DB) httperror.AppError {
	return planErr(ctx, "locking the plan",
		u.tx(ctx, tx).Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "plan:"+userId).Error)
}

func (u planRepository) AddExtra(ctx context.Context, e entity.PlanExtra, db *gorm.DB) httperror.AppError {
	return planErr(ctx, "adding credits", u.tx(ctx, db).Create(&e).Error)
}

func (u planRepository) RemoveExtras(ctx context.Context, paymentId string, db *gorm.DB) httperror.AppError {
	return planErr(ctx, "removing credits", u.tx(ctx, db).Where("payment_id = ?", paymentId).Delete(&entity.PlanExtra{}).Error)
}

func (u planRepository) Extras(
	ctx context.Context, userId string, since time.Time, db *gorm.DB,
) (map[featureenum.Feature]int, httperror.AppError) {
	var rows []struct {
		Feature featureenum.Feature
		N       int
	}
	err := u.tx(ctx, db).Raw(`
		SELECT e.feature, SUM(e.amount) - (
			SELECT count(*) FROM plan_uses x
			WHERE x.user_id = @user AND x.feature = e.feature AND x.extra AND x.created_at >= @since AND x.deleted_at IS NULL
		) AS n
		FROM plan_extras e WHERE e.user_id = @user AND e.created_at >= @since GROUP BY e.feature`,
		map[string]any{"user": userId, "since": since}).Scan(&rows).Error
	out := make(map[featureenum.Feature]int, len(rows))
	for _, r := range rows {
		out[r.Feature] = max(0, r.N)
	}

	return out, planErr(ctx, "counting extra credits", err)
}

func (u planRepository) Ending(
	ctx context.Context, now time.Time, first, last time.Duration, db *gorm.DB,
) ([]EndingPlan, httperror.AppError) {
	var rows []EndingPlan
	err := u.tx(ctx, db).Raw(`
		UPDATE user_plans SET reminded_at = @now
		WHERE deleted_at IS NULL AND plan <> 'FREE' AND ends_at > @now AND ends_at - starts_at > @first * interval '1 second' AND (
			(ends_at <= @firstFrom AND (reminded_at IS NULL OR reminded_at < ends_at - @first * interval '1 second')) OR
			(ends_at <= @lastFrom AND reminded_at < ends_at - @last * interval '1 second'))
		RETURNING user_id, plan, ends_at`,
		map[string]any{
			"now": now, "first": first.Seconds(), "last": last.Seconds(), "firstFrom": now.Add(first), "lastFrom": now.Add(last),
		}).Scan(&rows).Error

	return rows, planErr(ctx, "finding plans that end", err)
}

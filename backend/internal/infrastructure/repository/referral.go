package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// ReferralRepository keeps whom each user can ask about a job, and the shared searches the people came from.
type ReferralRepository interface {
	// Get is the user's ask for a job; nil when there is none
	Get(ctx context.Context, userId string, jobId string, db *gorm.DB) (*entity.ReferralAsk, httperror.AppError)
	Save(ctx context.Context, ask *entity.ReferralAsk, db *gorm.DB) httperror.AppError
	// Change edits the ask with its row locked, so two changes at once both stay; nil when there is none
	Change(ctx context.Context, userId string, jobId string, edit func(*entity.ReferralAsk) httperror.AppError, db *gorm.DB) (
		*entity.ReferralAsk, httperror.AppError)
	// Search is what the last search at a company found; nil when there was none
	Search(ctx context.Context, companyId string, kind string, db *gorm.DB) (*entity.PeopleSearch, httperror.AppError)
	SaveSearch(ctx context.Context, s entity.PeopleSearch, db *gorm.DB) httperror.AppError
	SearchesSince(ctx context.Context, since time.Time, db *gorm.DB) (int64, httperror.AppError)
	DeleteSearchesBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type referralRepository struct {
	DB *gorm.DB
}

func NewReferralRepository(db *gorm.DB) ReferralRepository {
	return &referralRepository{DB: db}
}

func (u referralRepository) tx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db != nil {
		return db.WithContext(ctx)
	}

	return u.DB.WithContext(ctx)
}

func referralErr(ctx context.Context, what string, err error) httperror.AppError {
	if err == nil {
		return nil
	}
	logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", what, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, what+" failed")
}

func (u referralRepository) Get(
	ctx context.Context, userId string, jobId string, db *gorm.DB,
) (*entity.ReferralAsk, httperror.AppError) {
	var rows []entity.ReferralAsk
	err := u.tx(ctx, db).Where("user_id = ? AND job_id = ?", userId, jobId).Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, referralErr(ctx, "reading the referral", err)
	}

	return &rows[0], nil
}

func (u referralRepository) Save(ctx context.Context, ask *entity.ReferralAsk, db *gorm.DB) httperror.AppError {
	if ask.ID == "" {
		ask.ID = entity.NewID()
	}
	err := u.tx(ctx, db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "job_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"message", "note", "people", "updated_at"}),
	}).Create(ask).Error

	return referralErr(ctx, "saving the referral", err)
}

func (u referralRepository) Change(
	ctx context.Context, userId string, jobId string, edit func(*entity.ReferralAsk) httperror.AppError, db *gorm.DB,
) (*entity.ReferralAsk, httperror.AppError) {
	var (
		ask     *entity.ReferralAsk
		refused httperror.AppError
	)
	err := u.tx(ctx, db).Transaction(func(tx *gorm.DB) error {
		var rows []entity.ReferralAsk
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND job_id = ?", userId, jobId).
			Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
			return err
		}
		if refused = edit(&rows[0]); refused != nil {
			return nil
		}
		ask = &rows[0]

		return tx.Save(ask).Error
	})
	if refused != nil {
		return nil, refused
	}

	return ask, referralErr(ctx, "saving the referral", err)
}

func (u referralRepository) Search(
	ctx context.Context, companyId string, kind string, db *gorm.DB,
) (*entity.PeopleSearch, httperror.AppError) {
	var rows []entity.PeopleSearch
	err := u.tx(ctx, db).Where("company_id = ? AND kind = ?", companyId, kind).Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, referralErr(ctx, "reading a people search", err)
	}

	return &rows[0], nil
}

func (u referralRepository) SaveSearch(ctx context.Context, s entity.PeopleSearch, db *gorm.DB) httperror.AppError {
	err := u.tx(ctx, db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "company_id"}, {Name: "kind"}},
		DoUpdates: clause.AssignmentColumns([]string{"people", "searched_at"}),
	}).Create(&s).Error

	return referralErr(ctx, "saving a people search", err)
}

func (u referralRepository) SearchesSince(ctx context.Context, since time.Time, db *gorm.DB) (int64, httperror.AppError) {
	var n int64
	err := u.tx(ctx, db).Model(&entity.PeopleSearch{}).Where("searched_at >= ?", since).Count(&n).Error

	return n, referralErr(ctx, "counting people searches", err)
}

func (u referralRepository) DeleteSearchesBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError) {
	res := u.tx(ctx, db).Where("searched_at < ?", before).Delete(&entity.PeopleSearch{})

	return res.RowsAffected, referralErr(ctx, "deleting old people searches", res.Error)
}

package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/printstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// WrittenResumeRepository keeps the resumes users write in the resume writer.
type WrittenResumeRepository interface {
	// List returns the user's resumes, last changed first, without their source
	List(ctx context.Context, userId string, db *gorm.DB) ([]entity.WrittenResume, httperror.AppError)
	Get(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.WrittenResume, httperror.AppError)
	// Create adds a resume unless the user already has max of them (false)
	Create(ctx context.Context, w entity.WrittenResume, max int, db *gorm.DB) (bool, httperror.AppError)
	// SaveText stores an edit made on revision w.Revision, or on a later one the same editor saved itself, and returns
	// the new revision; 0 when a newer one is stored
	SaveText(ctx context.Context, w entity.WrittenResume, db *gorm.DB) (int, httperror.AppError)
	SetPrintState(ctx context.Context, userId string, id string, state printstateenum.PrintState, db *gorm.DB) httperror.AppError
	// Printed makes key the resume's PDF, showing revision; false when it is gone or already has a PDF this new
	Printed(ctx context.Context, userId string, id string, revision int, key string, db *gorm.DB) (bool, httperror.AppError)
	SetResume(ctx context.Context, userId string, id string, resumeId string, db *gorm.DB) httperror.AppError
	Delete(ctx context.Context, userId string, id string, db *gorm.DB) httperror.AppError
}

type writtenResumeRepository struct {
	DB *gorm.DB
}

func NewWrittenResumeRepository(db *gorm.DB) WrittenResumeRepository {
	return &writtenResumeRepository{DB: db}
}

func (u writtenResumeRepository) tx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db == nil {
		db = u.DB
	}

	return db.WithContext(ctx)
}

func (u writtenResumeRepository) one(ctx context.Context, userId string, id string, db *gorm.DB) *gorm.DB {
	return u.tx(ctx, db).Model(&entity.WrittenResume{}).Where("id = ? AND user_id = ?", id, userId)
}

func (u writtenResumeRepository) List(ctx context.Context, userId string, db *gorm.DB) ([]entity.WrittenResume, httperror.AppError) {
	list := []entity.WrittenResume{}
	err := u.tx(ctx, db).Omit("source", "target").Where("user_id = ?", userId).Order("updated_at DESC, id").Find(&list).Error

	return list, u.check(ctx, "listing written resumes", err)
}

func (u writtenResumeRepository) Get(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.WrittenResume, httperror.AppError) {
	var w entity.WrittenResume
	err := u.one(ctx, userId, id, db).First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &w, u.check(ctx, "reading a written resume", err)
}

func (u writtenResumeRepository) Create(ctx context.Context, w entity.WrittenResume, max int, db *gorm.DB) (bool, httperror.AppError) {
	res := u.tx(ctx, db).Exec(`INSERT INTO written_resumes (id, user_id, name, source, template, target, score, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, now(), now() WHERE (SELECT count(*) FROM written_resumes WHERE user_id = ?) < ?`,
		w.ID, w.UserId, w.Name, w.Source, w.Template, w.Target, w.Score, w.UserId, max)

	return res.RowsAffected == 1, u.check(ctx, "creating a written resume", res.Error)
}

func (u writtenResumeRepository) SaveText(ctx context.Context, w entity.WrittenResume, db *gorm.DB) (int, httperror.AppError) {
	revision := 0
	err := u.tx(ctx, db).Raw(`UPDATE written_resumes SET name = ?, source = ?, template = ?, target = ?, score = ?,
			editor = ?, editor_save = ?, revision = revision + 1, updated_at = ?
		WHERE id = ? AND user_id = ? AND (revision = ? OR revision > ? AND editor <> '' AND editor = ? AND editor_save < ?)
		RETURNING revision`,
		w.Name, w.Source, w.Template, w.Target, w.Score, w.Editor, w.EditorSave, time.Now(),
		w.ID, w.UserId, w.Revision, w.Revision, w.Editor, w.EditorSave).Scan(&revision).Error

	return revision, u.check(ctx, "saving a written resume", err)
}

func (u writtenResumeRepository) SetPrintState(
	ctx context.Context, userId string, id string, state printstateenum.PrintState, db *gorm.DB,
) httperror.AppError {
	return u.check(ctx, "noting the print", u.one(ctx, userId, id, db).UpdateColumn("print_state", state).Error)
}

func (u writtenResumeRepository) Printed(
	ctx context.Context, userId string, id string, revision int, key string, db *gorm.DB,
) (bool, httperror.AppError) {
	res := u.one(ctx, userId, id, db).
		Where("print_revision < ? OR print_revision = ? AND print_state <> ?", revision, revision, printstateenum.READY).
		UpdateColumns(map[string]any{
			"print_state": printstateenum.READY, "print_revision": revision, "print_key": key,
		})

	return res.RowsAffected == 1, u.check(ctx, "storing the print", res.Error)
}

func (u writtenResumeRepository) SetResume(ctx context.Context, userId string, id string, resumeId string, db *gorm.DB) httperror.AppError {
	return u.check(ctx, "linking the resume", u.one(ctx, userId, id, db).UpdateColumn("resume_id", resumeId).Error)
}

func (u writtenResumeRepository) Delete(ctx context.Context, userId string, id string, db *gorm.DB) httperror.AppError {
	return u.check(ctx, "deleting a written resume", u.one(ctx, userId, id, db).Delete(&entity.WrittenResume{}).Error)
}

func (u writtenResumeRepository) check(ctx context.Context, doing string, err error) httperror.AppError {
	if err == nil {
		return nil
	}
	logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", doing, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, doing+" failed")
}

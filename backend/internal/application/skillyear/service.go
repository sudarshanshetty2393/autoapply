package skillyear

import (
	"context"
	"fmt"
	"math"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// yearsPrecision rounds years to one decimal (1.55 → 1.6).
const yearsPrecision = 10

type SkillYearService interface {
	ListSkillYears(ctx context.Context, userId string) ([]SkillYearItem, httperror.AppError)
	SaveSkillYears(ctx context.Context, userId string, req SaveSkillYearsRequest) ([]SkillYearItem, httperror.AppError)
}

type skillYearService struct {
	skillYearRepo repository.SkillYearRepository
	transactor    repository.Transactor
	maxItems      int
}

func NewSkillYearService(
	skillYearRepo repository.SkillYearRepository, transactor repository.Transactor, maxItems int,
) SkillYearService {
	return &skillYearService{
		skillYearRepo: skillYearRepo,
		transactor:    transactor,
		maxItems:      maxItems,
	}
}

func (s *skillYearService) ListSkillYears(ctx context.Context, userId string) ([]SkillYearItem, httperror.AppError) {
	items, err := s.skillYearRepo.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	return toItems(items), nil
}

// SaveSkillYears replaces the whole list. Names are normalized ("golang" → "Go").
func (s *skillYearService) SaveSkillYears(
	ctx context.Context, userId string, req SaveSkillYearsRequest,
) ([]SkillYearItem, httperror.AppError) {
	if len(req.Items) > s.maxItems {
		return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf("at most %d skills", s.maxItems))
	}

	dict := skills.Default()
	seen := map[string]bool{}
	rows := make([]entity.SkillYear, 0, len(req.Items))

	for _, item := range req.Items {
		name := dict.Normalize(item.Skill)
		key := strings.ToLower(name)

		if seen[key] {
			return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf("skill %q is listed twice", name))
		}
		seen[key] = true

		rows = append(rows, entity.SkillYear{UserId: userId, Skill: name, Years: math.Round(item.Years*yearsPrecision) / yearsPrecision})
	}

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		return s.skillYearRepo.ReplaceAll(ctx, userId, rows, tx)
	})
	if err != nil {
		return nil, err
	}

	return s.ListSkillYears(ctx, userId)
}

func toItems(rows []entity.SkillYear) []SkillYearItem {
	items := make([]SkillYearItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, SkillYearItem{Skill: r.Skill, Years: r.Years})
	}

	return items
}

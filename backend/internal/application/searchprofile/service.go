package searchprofile

import (
	"context"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
)

const MsgSearchProfileNotFound = "search profile not found"

// ChangeListener is told when a user's search settings change, so matching can rerun (B6).
type ChangeListener interface {
	SearchSettingsChanged(ctx context.Context, userId string) httperror.AppError
}

type SearchProfileService interface {
	ListSearchProfiles(ctx context.Context, userId string) ([]SearchProfileResponse, httperror.AppError)
	GetSearchProfile(ctx context.Context, userId string, id string) (SearchProfileResponse, httperror.AppError)
	CreateSearchProfile(ctx context.Context, userId string, req SearchProfileRequest) (SearchProfileResponse, httperror.AppError)
	UpdateSearchProfile(ctx context.Context, userId string, id string, req SearchProfileRequest) (SearchProfileResponse, httperror.AppError)
	DeleteSearchProfile(ctx context.Context, userId string, id string) httperror.AppError
	SearchOptions() SearchOptionsResponse
}

type searchProfileService struct {
	searchProfileRepo repository.SearchProfileRepository
	listener          ChangeListener
	plans             plan.Gate
	settings          Settings
}

func NewSearchProfileService(
	searchProfileRepo repository.SearchProfileRepository, listener ChangeListener, plans plan.Gate, settings Settings,
) SearchProfileService {
	return &searchProfileService{
		searchProfileRepo: searchProfileRepo,
		listener:          listener,
		plans:             plans,
		settings:          settings,
	}
}

func (s *searchProfileService) ListSearchProfiles(ctx context.Context, userId string) ([]SearchProfileResponse, httperror.AppError) {
	profiles, err := s.searchProfileRepo.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]SearchProfileResponse, 0, len(profiles))
	for _, p := range profiles {
		resp = append(resp, toResponse(p))
	}

	return resp, nil
}

func (s *searchProfileService) GetSearchProfile(ctx context.Context, userId string, id string) (SearchProfileResponse, httperror.AppError) {
	profile, err := s.get(ctx, userId, id)
	if err != nil {
		return SearchProfileResponse{}, err
	}

	return toResponse(profile), nil
}

// CreateSearchProfile starts from the env defaults and applies the fields sent.
func (s *searchProfileService) CreateSearchProfile(
	ctx context.Context, userId string, req SearchProfileRequest,
) (SearchProfileResponse, httperror.AppError) {
	count, err := s.searchProfileRepo.CountByUserId(ctx, userId, nil)
	if err != nil {
		return SearchProfileResponse{}, err
	}

	if err := s.plans.Room(ctx, userId, featureenum.SEARCHES, count); err != nil {
		return SearchProfileResponse{}, err
	}

	profile := s.defaults(userId)
	if err := s.apply(&profile, req); err != nil {
		return SearchProfileResponse{}, err
	}

	if err := s.validate(profile); err != nil {
		return SearchProfileResponse{}, err
	}

	saved, err := s.searchProfileRepo.Save(ctx, profile, nil)
	if err != nil {
		return SearchProfileResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s created search profile %s", userId, saved.ID)
	s.notify(ctx, userId)

	return toResponse(saved), nil
}

func (s *searchProfileService) UpdateSearchProfile(
	ctx context.Context, userId string, id string, req SearchProfileRequest,
) (SearchProfileResponse, httperror.AppError) {
	profile, err := s.get(ctx, userId, id)
	if err != nil {
		return SearchProfileResponse{}, err
	}

	if err := s.apply(&profile, req); err != nil {
		return SearchProfileResponse{}, err
	}

	if err := s.validate(profile); err != nil {
		return SearchProfileResponse{}, err
	}

	saved, err := s.searchProfileRepo.Save(ctx, profile, nil)
	if err != nil {
		return SearchProfileResponse{}, err
	}

	s.notify(ctx, userId)

	return toResponse(saved), nil
}

func (s *searchProfileService) DeleteSearchProfile(ctx context.Context, userId string, id string) httperror.AppError {
	profile, err := s.get(ctx, userId, id)
	if err != nil {
		return err
	}

	if err := s.searchProfileRepo.Delete(ctx, profile.ID, nil); err != nil {
		return err
	}

	s.notify(ctx, userId)

	return nil
}

func (s *searchProfileService) get(ctx context.Context, userId string, id string) (entity.SearchProfile, httperror.AppError) {
	profile, err := s.searchProfileRepo.GetById(ctx, userId, id, nil)
	if err != nil {
		return entity.SearchProfile{}, err
	}

	if profile == nil {
		return entity.SearchProfile{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgSearchProfileNotFound)
	}

	return *profile, nil
}

// notify asks matching to rerun; a failure there must not fail the settings change.
func (s *searchProfileService) notify(ctx context.Context, userId string) {
	if s.listener == nil {
		return
	}

	if err := s.listener.SearchSettingsChanged(ctx, userId); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not queue rematch for user %s: %s", userId, err.Message)
	}
}

func (s *searchProfileService) defaults(userId string) entity.SearchProfile {
	d := s.settings
	band := experiencebandenum.ExperienceBand(d.DefaultExperienceBand)
	minYears, maxYears := band.Years()

	return entity.SearchProfile{
		UserId:             userId,
		Name:               d.DefaultName,
		IsEnabled:          true,
		JobCategories:      pq.StringArray(d.DefaultJobCategories),
		TargetRoles:        pq.StringArray(d.DefaultTargetRoles),
		ExcludedTitleWords: pq.StringArray(d.DefaultExcludedTitleWords),
		MinCtcLpa:          d.DefaultMinCtcLpa,
		UnknownSalaryRule:  unknownsalaryenum.UnknownSalaryRule(d.DefaultUnknownSalaryRule),
		ExperienceBand:     &band,
		ExperienceMinYears: minYears,
		ExperienceMaxYears: maxYears,
		Places:             pq.StringArray(d.DefaultPlaces),
		WorkModes:          pq.StringArray(d.DefaultWorkModes),
		Tier1CompanyIds:    pq.StringArray{},
		Tier2CompanyIds:    pq.StringArray{},
		Tier3CompanyIds:    pq.StringArray{},
		BlockedCompanyIds:  pq.StringArray{},
		CompanyTypes:       pq.StringArray{},
		RequiredSkills:     pq.StringArray{},
		ExcludedSkills:     pq.StringArray{},
		FreshnessDays:      d.DefaultFreshnessDays,
		ApplyMode:          applymodeenum.ApplyMode(d.DefaultApplyMode),
		AutoApplyMinScore:  d.DefaultAutoApplyMinScore,
		MinMatchScore:      d.DefaultMinMatchScore,
		WeightRole:         d.DefaultWeights.Role,
		WeightMustHave:     d.DefaultWeights.MustHave,
		WeightNiceToHave:   d.DefaultWeights.NiceToHave,
		WeightSimilarity:   d.DefaultWeights.Similarity,
	}
}

func toResponse(p entity.SearchProfile) SearchProfileResponse {
	return SearchProfileResponse{
		Id:                 p.ID,
		Name:               p.Name,
		IsEnabled:          p.IsEnabled,
		JobCategories:      nonNil(p.JobCategories),
		TargetRoles:        nonNil(p.TargetRoles),
		ExcludedTitleWords: nonNil(p.ExcludedTitleWords),
		MinCtcLpa:          p.MinCtcLpa,
		MaxCtcLpa:          p.MaxCtcLpa,
		UnknownSalaryRule:  string(p.UnknownSalaryRule),
		ExperienceMinYears: p.ExperienceMinYears,
		ExperienceMaxYears: p.ExperienceMaxYears,
		ExperienceBand:     bandString(p.ExperienceBand),
		IncludeInternships: p.IncludeInternships,
		Places:             nonNil(p.Places),
		WorkModes:          nonNil(p.WorkModes),
		Tier1CompanyIds:    nonNil(p.Tier1CompanyIds),
		Tier2CompanyIds:    nonNil(p.Tier2CompanyIds),
		Tier3CompanyIds:    nonNil(p.Tier3CompanyIds),
		BlockedCompanyIds:  nonNil(p.BlockedCompanyIds),
		CompanyTypes:       nonNil(p.CompanyTypes),
		RequiredSkills:     nonNil(p.RequiredSkills),
		ExcludedSkills:     nonNil(p.ExcludedSkills),
		FreshnessDays:      p.FreshnessDays,
		ApplyMode:          string(p.ApplyMode),
		AutoApplyMinScore:  p.AutoApplyMinScore,
		MinMatchScore:      p.MinMatchScore,
		Weights: Weights{
			Role: p.WeightRole, MustHave: p.WeightMustHave, NiceToHave: p.WeightNiceToHave, Similarity: p.WeightSimilarity,
		},
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func bandString(b *experiencebandenum.ExperienceBand) *string {
	if b == nil {
		return nil
	}
	v := string(*b)

	return &v
}

// SearchOptions are the cities, countries and experience bands a search can pick from, and a new search's defaults.
func (s *searchProfileService) SearchOptions() SearchOptionsResponse {
	resp := SearchOptionsResponse{Defaults: SearchDefaults{
		JobCategories: nonNil(s.settings.DefaultJobCategories), Places: nonNil(s.settings.DefaultPlaces),
		WorkModes: nonNil(s.settings.DefaultWorkModes),
	}}
	for _, c := range place.IndiaCities() {
		resp.Cities = append(resp.Cities, CityOption{Key: c.Key, Name: c.Name, State: c.State})
	}
	for _, c := range place.Countries() {
		resp.Countries = append(resp.Countries, CountryOption{Code: c.Code, Name: c.Name})
	}
	for _, b := range experiencebandenum.Ordered {
		lo, hi := b.Years()
		resp.Bands = append(resp.Bands, BandOption{Band: string(b), MinYears: lo, MaxYears: hi})
	}

	return resp
}

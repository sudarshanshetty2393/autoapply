package searchprofile

import (
	"fmt"
	"strings"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companytypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/workmodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	maxNameLength     = 60
	maxItemLength     = 60
	maxExperienceYrs  = 40
	maxCtcLpa         = 1000
	maxScore          = 100
	weightsTotal      = 100
	minFreshnessDays  = 1
	msgWeightsTotal   = "weights must add up to 100"
	msgCompanyTwice   = "company %s is listed in more than one tier or the blocklist"
	msgInvalidChoice  = "%s must be one of %s"
	msgListTooLong    = "%s can have at most %d entries"
	msgItemTooLong    = "%s entries must be 1-%d characters"
	msgRangeInvalid   = "%s must be between %d and %d"
	msgMinAboveMaxExp = "experienceMinYears must not be above experienceMaxYears"
	msgMinAboveMaxCtc = "minCtcLpa must not be above maxCtcLpa"
)

// apply copies the fields present in req onto p, cleaning lists on the way.
func (s *searchProfileService) apply(p *entity.SearchProfile, req SearchProfileRequest) httperror.AppError {
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.IsEnabled != nil {
		p.IsEnabled = *req.IsEnabled
	}
	if req.MinCtcLpa != nil {
		p.MinCtcLpa = *req.MinCtcLpa
	}
	if req.MaxCtcLpa != nil {
		p.MaxCtcLpa = req.MaxCtcLpa
		if *req.MaxCtcLpa == 0 {
			p.MaxCtcLpa = nil
		}
	}
	if req.UnknownSalaryRule != nil {
		p.UnknownSalaryRule = unknownsalaryenum.UnknownSalaryRule(strings.ToUpper(*req.UnknownSalaryRule))
	}
	if req.ExperienceMinYears != nil {
		p.ExperienceMinYears = *req.ExperienceMinYears
		p.ExperienceBand = nil
	}
	if req.ExperienceMaxYears != nil {
		p.ExperienceMaxYears = *req.ExperienceMaxYears
		p.ExperienceBand = nil
	}
	if req.ExperienceBand != nil {
		if err := applyBand(p, *req.ExperienceBand); err != nil {
			return err
		}
	}
	if req.IncludeInternships != nil {
		p.IncludeInternships = *req.IncludeInternships
	}
	if req.Places != nil {
		places, err := s.cleanPlaces(*req.Places)
		if err != nil {
			return err
		}
		p.Places = places
	}
	if req.FreshnessDays != nil {
		p.FreshnessDays = *req.FreshnessDays
	}
	if req.ApplyMode != nil {
		p.ApplyMode = applymodeenum.ApplyMode(strings.ToUpper(*req.ApplyMode))
	}
	if req.AutoApplyMinScore != nil {
		p.AutoApplyMinScore = *req.AutoApplyMinScore
	}
	if req.MinMatchScore != nil {
		p.MinMatchScore = *req.MinMatchScore
	}
	if req.Weights != nil {
		p.WeightRole, p.WeightMustHave = req.Weights.Role, req.Weights.MustHave
		p.WeightNiceToHave, p.WeightSimilarity = req.Weights.NiceToHave, req.Weights.Similarity
	}

	return s.applyLists(p, req)
}

func (s *searchProfileService) applyLists(p *entity.SearchProfile, req SearchProfileRequest) httperror.AppError {
	type listField struct {
		name   string
		value  *[]string
		target *pq.StringArray
		clean  func(string) string
	}

	upper := strings.ToUpper
	normalizeSkill := skills.Default().Normalize

	fields := []listField{
		{"jobCategories", req.JobCategories, &p.JobCategories, upper},
		{"targetRoles", req.TargetRoles, &p.TargetRoles, nil},
		{"excludedTitleWords", req.ExcludedTitleWords, &p.ExcludedTitleWords, nil},
		{"workModes", req.WorkModes, &p.WorkModes, upper},
		{"tier1CompanyIds", req.Tier1CompanyIds, &p.Tier1CompanyIds, nil},
		{"tier2CompanyIds", req.Tier2CompanyIds, &p.Tier2CompanyIds, nil},
		{"tier3CompanyIds", req.Tier3CompanyIds, &p.Tier3CompanyIds, nil},
		{"blockedCompanyIds", req.BlockedCompanyIds, &p.BlockedCompanyIds, nil},
		{"companyTypes", req.CompanyTypes, &p.CompanyTypes, upper},
		{"requiredSkills", req.RequiredSkills, &p.RequiredSkills, normalizeSkill},
		{"excludedSkills", req.ExcludedSkills, &p.ExcludedSkills, normalizeSkill},
	}

	for _, f := range fields {
		if f.value == nil {
			continue
		}

		cleaned, err := s.cleanList(f.name, *f.value, f.clean)
		if err != nil {
			return err
		}

		*f.target = cleaned
	}

	return nil
}

// cleanList trims entries, drops empties and case-insensitive duplicates, and enforces limits.
func (s *searchProfileService) cleanList(name string, values []string, clean func(string) string) ([]string, httperror.AppError) {
	seen := map[string]bool{}
	result := []string{}

	for _, v := range values {
		v = strings.Join(strings.Fields(v), " ")
		if clean != nil {
			v = clean(v)
		}
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		if len([]rune(v)) > maxItemLength {
			return nil, badRequest(fmt.Sprintf(msgItemTooLong, name, maxItemLength))
		}
		seen[strings.ToLower(v)] = true
		result = append(result, v)
	}

	if len(result) > s.settings.MaxListItems {
		return nil, badRequest(fmt.Sprintf(msgListTooLong, name, s.settings.MaxListItems))
	}

	return result, nil
}

// validate checks the whole profile after defaults and changes are applied.
func (s *searchProfileService) validate(p entity.SearchProfile) httperror.AppError {
	if p.Name == "" || len([]rune(p.Name)) > maxNameLength {
		return badRequest(fmt.Sprintf("name must be 1-%d characters", maxNameLength))
	}

	if len(p.JobCategories) == 0 {
		return badRequest("jobCategories must have at least 1 entry")
	}

	if err := checkRanges(p, s.settings.MaxFreshnessDays); err != nil {
		return err
	}

	if err := checkChoices(p); err != nil {
		return err
	}

	sum := p.WeightRole + p.WeightMustHave + p.WeightNiceToHave + p.WeightSimilarity
	if sum != weightsTotal || p.WeightRole < 0 || p.WeightMustHave < 0 || p.WeightNiceToHave < 0 || p.WeightSimilarity < 0 {
		return badRequest(msgWeightsTotal)
	}

	return checkCompanies(p)
}

func checkRanges(p entity.SearchProfile, maxFreshness int) httperror.AppError {
	if p.MinCtcLpa < 0 || p.MinCtcLpa > maxCtcLpa {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "minCtcLpa", 0, maxCtcLpa))
	}
	if p.MaxCtcLpa != nil && (*p.MaxCtcLpa < 0 || *p.MaxCtcLpa > maxCtcLpa) {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "maxCtcLpa", 0, maxCtcLpa))
	}
	if p.MaxCtcLpa != nil && p.MinCtcLpa > *p.MaxCtcLpa {
		return badRequest(msgMinAboveMaxCtc)
	}
	if p.ExperienceMinYears < 0 || p.ExperienceMaxYears > maxExperienceYrs {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "experience", 0, maxExperienceYrs))
	}
	if p.ExperienceMinYears > p.ExperienceMaxYears {
		return badRequest(msgMinAboveMaxExp)
	}
	if p.FreshnessDays < minFreshnessDays || p.FreshnessDays > maxFreshness {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "freshnessDays", minFreshnessDays, maxFreshness))
	}
	if p.MinMatchScore < 0 || p.MinMatchScore > maxScore {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "minMatchScore", 0, maxScore))
	}
	if p.AutoApplyMinScore < 0 || p.AutoApplyMinScore > maxScore {
		return badRequest(fmt.Sprintf(msgRangeInvalid, "autoApplyMinScore", 0, maxScore))
	}

	return nil
}

func checkChoices(p entity.SearchProfile) httperror.AppError {
	if _, ok := unknownsalaryenum.UnknownSalaryRuleEnumMap[string(p.UnknownSalaryRule)]; !ok {
		return badRequest(fmt.Sprintf(msgInvalidChoice, "unknownSalaryRule", "SKIP, BAND_ESTIMATE, REVIEW"))
	}
	if _, ok := applymodeenum.ApplyModeEnumMap[string(p.ApplyMode)]; !ok {
		return badRequest(fmt.Sprintf(msgInvalidChoice, "applyMode", "FULL_AUTO, REVIEW_FIRST, AUTO_ABOVE_SCORE"))
	}

	for _, c := range p.JobCategories {
		if c == string(jobcategoryenum.OTHER) || jobcategoryenum.JobCategoryEnumMap[c] == "" {
			return badRequest(fmt.Sprintf(msgInvalidChoice, "jobCategories", selectableCategories()))
		}
	}

	for _, m := range p.WorkModes {
		if _, ok := workmodeenum.WorkModeEnumMap[m]; !ok {
			return badRequest(fmt.Sprintf(msgInvalidChoice, "workModes", "ONSITE, HYBRID, REMOTE"))
		}
	}
	if len(p.WorkModes) == 0 {
		return badRequest("workModes must have at least 1 entry")
	}

	for _, t := range p.CompanyTypes {
		if _, ok := companytypeenum.CompanyTypeEnumMap[t]; !ok {
			return badRequest(fmt.Sprintf(msgInvalidChoice, "companyTypes", "PRODUCT, STARTUP, MNC, SERVICE"))
		}
	}

	return nil
}

func selectableCategories() string {
	names := make([]string, 0, len(jobcategoryenum.Selectable))
	for _, c := range jobcategoryenum.Selectable {
		names = append(names, string(c))
	}

	return strings.Join(names, ", ")
}

// checkCompanies makes sure a company sits in at most one tier or the blocklist.
func checkCompanies(p entity.SearchProfile) httperror.AppError {
	seen := map[string]bool{}

	for _, list := range [][]string{p.Tier1CompanyIds, p.Tier2CompanyIds, p.Tier3CompanyIds, p.BlockedCompanyIds} {
		for _, id := range list {
			if seen[id] {
				return badRequest(fmt.Sprintf(msgCompanyTwice, id))
			}
			seen[id] = true
		}
	}

	return nil
}

func badRequest(message string) httperror.AppError {
	return httperror.NewHTTPError(httperror.BAD_REQUEST, message)
}

// applyBand sets the experience band and the years range it stands for; "" keeps the range and clears the band
// (a range set by hand).
func applyBand(p *entity.SearchProfile, value string) httperror.AppError {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		p.ExperienceBand = nil
		return nil
	}

	band, ok := experiencebandenum.ExperienceBandEnumMap[value]
	if !ok {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf(msgInvalidChoice, "experienceBand", "FRESHER, JUNIOR, MID, SENIOR"))
	}
	p.ExperienceBand = &band
	p.ExperienceMinYears, p.ExperienceMaxYears = band.Years()

	return nil
}

// cleanPlaces checks and normalises the places a person can work: INDIA, REMOTE_INDIA, CITY:<city> (any spelling
// of an Indian city becomes its key) and COUNTRY:<code>.
func (s *searchProfileService) cleanPlaces(values []string) (pq.StringArray, httperror.AppError) {
	cleaned := pq.StringArray{}
	seen := map[string]bool{}

	for _, v := range values {
		token, ok := place.CleanWanted(v)
		if !ok {
			return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf("places: %q is not a place we know", v))
		}
		if seen[token] {
			continue
		}
		seen[token] = true
		cleaned = append(cleaned, token)
	}
	if len(cleaned) > s.settings.MaxListItems {
		return nil, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf(msgListTooLong, "places", s.settings.MaxListItems))
	}

	return cleaned, nil
}

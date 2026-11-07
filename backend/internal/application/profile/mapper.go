package profile

import (
	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
)

// applyRequest copies every section present in req onto p.
func applyRequest(p *entity.Profile, req ProfileRequest) {
	if s := req.Personal; s != nil {
		p.FullName, p.ContactEmail, p.DateOfBirth, p.Gender = s.FullName, s.Email, s.DateOfBirth, s.Gender
		p.PhoneCountryCode, p.PhoneNumber = nil, nil
		if s.Phone != nil {
			p.PhoneCountryCode, p.PhoneNumber = &s.Phone.CountryCode, &s.Phone.Number
		}
	}

	if s := req.Location; s != nil {
		p.CurrentCity, p.Address, p.WillingToRelocate = s.CurrentCity, s.Address, s.WillingToRelocate
		p.PreferredCities = pq.StringArray(s.PreferredCities)
	}

	if s := req.Links; s != nil {
		p.LinkedinURL, p.GithubURL, p.PortfolioURL, p.LeetcodeURL = s.Linkedin, s.Github, s.Portfolio, s.Leetcode
		p.OtherProfiles = pq.StringArray(s.OtherProfiles)
	}

	if s := req.WorkAuthorization; s != nil {
		p.Citizenship, p.WorkPermitStatus, p.NeedsSponsorship = s.Citizenship, s.WorkPermitStatus, s.NeedsSponsorship
	}

	if s := req.Employment; s != nil {
		p.CurrentCompany, p.CurrentTitle = s.CurrentCompany, s.CurrentTitle
		p.TotalExpMonths, p.RelevantExpMonths = toMonths(s.TotalExperience), toMonths(s.RelevantExperience)
	}

	if s := req.Compensation; s != nil {
		p.CurrentCtcLpa, p.ExpectedCtcLpa, p.NoticePeriodDays = s.CurrentCtcLpa, s.ExpectedCtcLpa, s.NoticePeriodDays
		p.CanJoinImmediately, p.LastWorkingDay = s.CanJoinImmediately, s.LastWorkingDay
	}

	if s := req.Education; s != nil {
		p.Degree, p.Branch, p.College, p.University, p.GraduationYear = s.Degree, s.Branch, s.College, s.University, s.GraduationYear
		p.Cgpa, p.TenthScore, p.TwelfthScore = s.Cgpa, s.TenthScore, s.TwelfthScore
	}

	if s := req.Diversity; s != nil {
		p.Ethnicity = valueOrDefault(s.Ethnicity)
		p.DisabilityStatus = valueOrDefault(s.DisabilityStatus)
		p.VeteranStatus = valueOrDefault(s.VeteranStatus)
	}
}

func toResponse(p entity.Profile) ProfileResponse {
	resp := ProfileResponse{
		Personal: PersonalSection{FullName: p.FullName, Email: p.ContactEmail, DateOfBirth: p.DateOfBirth, Gender: p.Gender},
		Location: LocationSection{
			CurrentCity: p.CurrentCity, Address: p.Address, WillingToRelocate: p.WillingToRelocate,
			PreferredCities: nonNil(p.PreferredCities),
		},
		Links: LinksSection{
			Linkedin: p.LinkedinURL, Github: p.GithubURL, Portfolio: p.PortfolioURL, Leetcode: p.LeetcodeURL,
			OtherProfiles: nonNil(p.OtherProfiles),
		},
		WorkAuthorization: WorkAuthorizationSection{
			Citizenship: p.Citizenship, WorkPermitStatus: p.WorkPermitStatus, NeedsSponsorship: p.NeedsSponsorship,
		},
		Employment: EmploymentSection{
			CurrentCompany: p.CurrentCompany, CurrentTitle: p.CurrentTitle,
			TotalExperience: fromMonths(p.TotalExpMonths), RelevantExperience: fromMonths(p.RelevantExpMonths),
		},
		Compensation: CompensationSection{
			CurrentCtcLpa: p.CurrentCtcLpa, ExpectedCtcLpa: p.ExpectedCtcLpa, NoticePeriodDays: p.NoticePeriodDays,
			CanJoinImmediately: p.CanJoinImmediately, LastWorkingDay: p.LastWorkingDay,
		},
		Education: EducationSection{
			Degree: p.Degree, Branch: p.Branch, College: p.College, University: p.University, GraduationYear: p.GraduationYear,
			Cgpa: p.Cgpa, TenthScore: p.TenthScore, TwelfthScore: p.TwelfthScore,
		},
		Diversity: DiversitySection{
			Ethnicity: strPtr(valueOrDefault(&p.Ethnicity)), DisabilityStatus: strPtr(valueOrDefault(&p.DisabilityStatus)),
			VeteranStatus: strPtr(valueOrDefault(&p.VeteranStatus)),
		},
	}

	if p.PhoneNumber != nil && p.PhoneCountryCode != nil {
		resp.Personal.Phone = &Phone{CountryCode: *p.PhoneCountryCode, Number: *p.PhoneNumber}
	}

	if !p.UpdatedAt.IsZero() {
		updated := p.UpdatedAt
		resp.UpdatedAt = &updated
	}

	return resp
}

func toMonths(e *Experience) *int {
	if e == nil {
		return nil
	}

	months := e.Years*MonthsPerYear + e.Months

	return &months
}

func fromMonths(months *int) *Experience {
	if months == nil {
		return nil
	}

	return &Experience{Years: *months / MonthsPerYear, Months: *months % MonthsPerYear}
}

func valueOrDefault(v *string) string {
	if v == nil || *v == "" {
		return PreferNotToSay
	}

	return *v
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func strPtr(v string) *string {
	return &v
}

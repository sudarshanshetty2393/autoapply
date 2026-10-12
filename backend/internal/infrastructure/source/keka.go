package source

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// kekaURL: https://{tenant}.keka.com/careers; the board token is the tenant.
var kekaURL = regexp.MustCompile(`(?i)^https?://([a-z0-9-]+)\.keka\.com(?:/|$)`)

// kekaYears: an experience value with no unit ("2-4", "5+") is in years.
var kekaYears = regexp.MustCompile(`(?i)year|yr`)

const (
	kekaPeriodMonth = 3
	kekaPeriodYear  = 4
	// INR amounts are entered in many ways: "3.6" means 3.6 lakh a year, "45000" a month, "900000" a year.
	kekaLakhBelow    = 100
	kekaMonthlyBelow = 200000
	lakhRupees       = 100000
)

// Keka reads careers pages hosted on Keka, used by many Indian companies. The public list (under /careers,
// the only path its robots.txt opens) has full descriptions, so one request reads a company.
type Keka struct {
	fetcher   *Fetcher
	baseURLFn func(tenant string) string // tests point this at a local server
}

func NewKeka(fetcher *Fetcher) *Keka {
	return &Keka{
		fetcher:   fetcher,
		baseURLFn: func(tenant string) string { return "https://" + tenant + ".keka.com" },
	}
}

func (k *Keka) ATS() atsenum.ATS { return atsenum.KEKA }

func (k *Keka) Detect(careersURL string) (string, bool) {
	m := kekaURL.FindStringSubmatch(careersURL)
	if m == nil || strings.EqualFold(m[1], "www") { // www.keka.com is Keka's own site, not a careers page
		return "", false
	}

	return strings.ToLower(m[1]), true
}

type kekaJob struct {
	Id             int    `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	DepartmentName string `json:"departmentName"`
	Experience     string `json:"experience"`
	PublishedOn    string `json:"publishedOn"`
	JobLocations   []struct {
		Name        string `json:"name"`
		City        string `json:"city"`
		State       string `json:"state"`
		CountryName string `json:"countryName"`
	} `json:"jobLocations"`
	SalaryRange *struct {
		Minimum      float64 `json:"minimum"`
		Maximum      float64 `json:"maximum"`
		Currency     string  `json:"currency"`
		SalaryPeriod int     `json:"salaryPeriod"`
	} `json:"salaryRange"`
}

func (k *Keka) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	tenant, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	base := k.baseURLFn(tenant)

	var jobs []kekaJob
	if err := k.fetcher.GetJSON(ctx, base+"/careers/api/jobs/default/active", &jobs); err != nil {
		return nil, err
	}

	records := make([]JobRecord, 0, len(jobs))

	for _, j := range jobs {
		locations := []string{}
		for _, l := range j.JobLocations {
			place := strings.Join(uniqueNonEmpty(l.City, l.State, l.CountryName), ", ")
			locations = append(locations, firstNonEmpty(place, l.Name))
		}

		text := HTMLToText(j.Description)

		record := JobRecord{
			ExternalId:     fmt.Sprint(j.Id),
			Title:          j.Title,
			Department:     j.DepartmentName,
			Locations:      uniqueNonEmpty(locations...),
			WorkMode:       guessWorkMode("", append(append([]string{}, locations...), j.Title)...),
			ExperienceText: firstNonEmpty(kekaExperience(j.Experience), findExperience(text)),
			PostedAt:       parseTime([]string{time.RFC3339Nano, time.RFC3339}, j.PublishedOn),
			JdText:         text,
			ApplyURL:       fmt.Sprintf("%s/careers/jobdetails/%d", base, j.Id),
		}

		if s := j.SalaryRange; s != nil && s.Maximum > 0 {
			low, high, currency, period := kekaSalary(s.Minimum, s.Maximum, s.Currency, s.SalaryPeriod)
			record.SalaryMin, record.SalaryMax, record.SalaryCurrency, record.SalaryPeriod = low, high, currency, period
		}

		records = append(records, record)
	}

	return records, nil
}

func kekaExperience(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || kekaYears.MatchString(value) {
		return value
	}

	return value + " years"
}

// kekaSalary reads a salary range. Keka's period code is often unset or wrong, so INR amounts are read by size;
// other currencies keep only a month or year code. Nothing is returned when the range can't be read.
func kekaSalary(minimum, maximum float64, currency string, period int) (*float64, *float64, string, string) {
	unit := ""

	switch {
	case strings.EqualFold(currency, "INR") && maximum < kekaLakhBelow:
		minimum, maximum, unit = minimum*lakhRupees, maximum*lakhRupees, "YEAR"
	case strings.EqualFold(currency, "INR") && maximum < kekaMonthlyBelow:
		unit = "MONTH"
	case strings.EqualFold(currency, "INR"):
		unit = "YEAR"
	case period == kekaPeriodMonth:
		unit = "MONTH"
	case period == kekaPeriodYear:
		unit = "YEAR"
	default:
		return nil, nil, "", ""
	}

	var low *float64
	if minimum > 0 {
		low = &minimum
	}

	return low, &maximum, strings.ToUpper(currency), unit
}

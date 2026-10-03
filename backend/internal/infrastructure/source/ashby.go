package source

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

var ashbyURL = regexp.MustCompile(`(?i)jobs\.ashbyhq\.com/([a-z0-9_.%-]+)`)

type Ashby struct {
	fetcher *Fetcher
	baseURL string
}

func NewAshby(fetcher *Fetcher) *Ashby {
	return &Ashby{fetcher: fetcher, baseURL: "https://api.ashbyhq.com"}
}

func (a *Ashby) ATS() atsenum.ATS { return atsenum.ASHBY }

func (a *Ashby) Detect(careersURL string) (string, bool) {
	if m := ashbyURL.FindStringSubmatch(careersURL); m != nil {
		if token, err := url.PathUnescape(m[1]); err == nil {
			return token, true
		}
	}

	return "", false
}

type ashbyResponse struct {
	Jobs []struct {
		Id                 string `json:"id"`
		Title              string `json:"title"`
		Department         string `json:"department"`
		Team               string `json:"team"`
		Location           string `json:"location"`
		SecondaryLocations []struct {
			Location string `json:"location"`
		} `json:"secondaryLocations"`
		PublishedAt      string `json:"publishedAt"`
		IsListed         bool   `json:"isListed"`
		IsRemote         bool   `json:"isRemote"`
		WorkplaceType    string `json:"workplaceType"`
		JobURL           string `json:"jobUrl"`
		ApplyURL         string `json:"applyUrl"`
		DescriptionPlain string `json:"descriptionPlain"`
		Compensation     *struct {
			SummaryComponents []struct {
				CompensationType string   `json:"compensationType"`
				Interval         string   `json:"interval"`
				CurrencyCode     string   `json:"currencyCode"`
				MinValue         *float64 `json:"minValue"`
				MaxValue         *float64 `json:"maxValue"`
			} `json:"summaryComponents"`
		} `json:"compensation"`
	} `json:"jobs"`
}

func (a *Ashby) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	var resp ashbyResponse
	endpoint := fmt.Sprintf("%s/posting-api/job-board/%s?includeCompensation=true", a.baseURL, url.PathEscape(token))
	if err := a.fetcher.GetJSON(ctx, endpoint, &resp); err != nil {
		return nil, err
	}

	records := make([]JobRecord, 0, len(resp.Jobs))

	for _, j := range resp.Jobs {
		if !j.IsListed {
			continue
		}

		locations := []string{j.Location}
		for _, s := range j.SecondaryLocations {
			locations = append(locations, s.Location)
		}

		workplace := j.WorkplaceType
		if j.IsRemote && workplace == "" {
			workplace = "remote"
		}

		text := CleanText(j.DescriptionPlain)

		record := JobRecord{
			ExternalId:     j.Id,
			Title:          j.Title,
			Department:     firstNonEmpty(j.Department, j.Team),
			Locations:      uniqueNonEmpty(locations...),
			WorkMode:       guessWorkMode(workplace, j.Location, j.Title),
			ExperienceText: findExperience(text),
			PostedAt:       parseTime([]string{time.RFC3339Nano, time.RFC3339}, j.PublishedAt),
			JdText:         text,
			ApplyURL:       firstNonEmpty(j.ApplyURL, j.JobURL),
		}

		if j.Compensation != nil {
			for _, c := range j.Compensation.SummaryComponents {
				if strings.EqualFold(c.CompensationType, "Salary") && c.MaxValue != nil {
					record.SalaryMin, record.SalaryMax = c.MinValue, c.MaxValue
					record.SalaryCurrency, record.SalaryPeriod = c.CurrencyCode, c.Interval
					break
				}
			}
		}

		records = append(records, record)
	}

	return records, nil
}

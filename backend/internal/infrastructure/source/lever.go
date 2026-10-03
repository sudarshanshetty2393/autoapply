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

var leverURL = regexp.MustCompile(`(?i)jobs\.(?:eu\.)?lever\.co/([a-z0-9_.-]+)`)

type Lever struct {
	fetcher *Fetcher
	baseURL string
}

func NewLever(fetcher *Fetcher) *Lever {
	return &Lever{fetcher: fetcher, baseURL: "https://api.lever.co"}
}

func (l *Lever) ATS() atsenum.ATS { return atsenum.LEVER }

func (l *Lever) Detect(careersURL string) (string, bool) {
	if m := leverURL.FindStringSubmatch(careersURL); m != nil {
		return m[1], true
	}

	return "", false
}

type leverPosting struct {
	Id               string `json:"id"`
	Text             string `json:"text"`
	CreatedAt        int64  `json:"createdAt"`
	DescriptionPlain string `json:"descriptionPlain"`
	AdditionalPlain  string `json:"additionalPlain"`
	WorkplaceType    string `json:"workplaceType"`
	HostedURL        string `json:"hostedUrl"`
	ApplyURL         string `json:"applyUrl"`
	Categories       struct {
		Location     string   `json:"location"`
		Team         string   `json:"team"`
		Department   string   `json:"department"`
		Commitment   string   `json:"commitment"`
		AllLocations []string `json:"allLocations"`
	} `json:"categories"`
	Lists []struct {
		Text    string `json:"text"`
		Content string `json:"content"`
	} `json:"lists"`
	SalaryRange *struct {
		Currency string  `json:"currency"`
		Interval string  `json:"interval"`
		Min      float64 `json:"min"`
		Max      float64 `json:"max"`
	} `json:"salaryRange"`
}

func (l *Lever) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	var postings []leverPosting
	if err := l.fetcher.GetJSON(ctx, fmt.Sprintf("%s/v0/postings/%s?mode=json", l.baseURL, url.PathEscape(token)), &postings); err != nil {
		return nil, err
	}

	records := make([]JobRecord, 0, len(postings))

	for _, p := range postings {
		var jd strings.Builder
		jd.WriteString(p.DescriptionPlain)
		for _, list := range p.Lists {
			jd.WriteString("\n\n" + list.Text + "\n" + HTMLToText(list.Content))
		}
		if p.AdditionalPlain != "" {
			jd.WriteString("\n\n" + p.AdditionalPlain)
		}
		text := CleanText(jd.String())

		department := p.Categories.Department
		if department == "" {
			department = p.Categories.Team
		}

		record := JobRecord{
			ExternalId:     p.Id,
			Title:          p.Text,
			Department:     department,
			Locations:      uniqueNonEmpty(append([]string{p.Categories.Location}, p.Categories.AllLocations...)...),
			WorkMode:       guessWorkMode(p.WorkplaceType, p.Categories.Location, p.Text),
			ExperienceText: findExperience(text),
			JdText:         text,
			ApplyURL:       firstNonEmpty(p.ApplyURL, p.HostedURL),
		}

		if p.CreatedAt > 0 {
			created := time.UnixMilli(p.CreatedAt).UTC()
			record.PostedAt = &created
		}

		if p.SalaryRange != nil && p.SalaryRange.Max > 0 {
			minValue, maxValue := p.SalaryRange.Min, p.SalaryRange.Max
			record.SalaryMin, record.SalaryMax = &minValue, &maxValue
			record.SalaryCurrency, record.SalaryPeriod = p.SalaryRange.Currency, p.SalaryRange.Interval
		}

		records = append(records, record)
	}

	return records, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

package source

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

var amazonURL = regexp.MustCompile(`(?i)^https?://(?:www\.)?amazon\.jobs(?:/|$)`)

const (
	amazonBoardToken = "amazon"
	amazonPageSize   = 100 // the most amazon.jobs returns per page
	amazonMaxPages   = 50
)

// amazonCountryCodes: amazon.jobs filters by ISO 3166 alpha-3 code, the other own-site boards by country name.
var amazonCountryCodes = map[string]string{
	"india": "IND", "united states": "USA", "united kingdom": "GBR", "canada": "CAN", "germany": "DEU",
	"singapore": "SGP", "ireland": "IRL", "japan": "JPN", "australia": "AUS", "united arab emirates": "ARE",
}

// Amazon reads amazon.jobs, Amazon's own careers site. Its public search returns descriptions with the list,
// so one request reads a page of 100 jobs.
type Amazon struct {
	fetcher *Fetcher
	country string
	baseURL string
}

func NewAmazon(fetcher *Fetcher, country string) *Amazon {
	return &Amazon{fetcher: fetcher, country: country, baseURL: "https://www.amazon.jobs"}
}

func (a *Amazon) ATS() atsenum.ATS { return atsenum.AMAZON }

func (a *Amazon) Detect(careersURL string) (string, bool) {
	if amazonURL.MatchString(careersURL) {
		return amazonBoardToken, true
	}

	return "", false
}

type amazonResponse struct {
	Hits int `json:"hits"`
	Jobs []struct {
		IdIcims                 string `json:"id_icims"`
		Title                   string `json:"title"`
		JobCategory             string `json:"job_category"`
		NormalizedLocation      string `json:"normalized_location"`
		Location                string `json:"location"`
		PostedDate              string `json:"posted_date"`
		JobPath                 string `json:"job_path"`
		Description             string `json:"description"`
		BasicQualifications     string `json:"basic_qualifications"`
		PreferredQualifications string `json:"preferred_qualifications"`
	} `json:"jobs"`
}

func (a *Amazon) FetchJobs(ctx context.Context, _ entity.Company) ([]JobRecord, error) {
	query := url.Values{"result_limit": {fmt.Sprint(amazonPageSize)}, "sort": {"recent"}}
	if code, ok := amazonCountryCodes[strings.ToLower(strings.TrimSpace(a.country))]; ok {
		query.Set("normalized_country_code[]", code)
	}

	records := []JobRecord{}

	for page := range amazonMaxPages {
		var resp amazonResponse
		query.Set("offset", fmt.Sprint(page*amazonPageSize))
		if err := a.fetcher.GetJSON(ctx, a.baseURL+"/en/search.json?"+query.Encode(), &resp); err != nil {
			return nil, err
		}

		for _, j := range resp.Jobs {
			if j.IdIcims == "" {
				continue
			}

			text := amazonJD(j.Description, j.BasicQualifications, j.PreferredQualifications)
			location := firstNonEmpty(j.NormalizedLocation, j.Location)

			records = append(records, JobRecord{
				ExternalId:     j.IdIcims,
				Title:          j.Title,
				Department:     j.JobCategory,
				Locations:      uniqueNonEmpty(location),
				WorkMode:       guessWorkMode("", location, j.Title),
				ExperienceText: findExperience(text),
				PostedAt:       parseTime([]string{"January 2, 2006"}, j.PostedDate),
				JdText:         text,
				ApplyURL:       a.baseURL + j.JobPath,
			})
		}

		if len(resp.Jobs) < amazonPageSize || (page+1)*amazonPageSize >= resp.Hits {
			break
		}
	}

	return records, nil
}

// amazonJD joins the description and the two qualification lists the way the job page shows them.
func amazonJD(description, basic, preferred string) string {
	parts := []string{HTMLToText(description)}
	if basic != "" {
		parts = append(parts, "Basic qualifications\n"+HTMLToText(basic))
	}
	if preferred != "" {
		parts = append(parts, "Preferred qualifications\n"+HTMLToText(preferred))
	}

	return CleanText(strings.Join(parts, "\n\n"))
}

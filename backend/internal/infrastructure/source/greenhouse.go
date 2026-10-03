package source

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

var greenhouseURL = regexp.MustCompile(`(?i)(?:boards|job-boards)(?:\.eu)?\.greenhouse\.io/(?:embed/job_board\?for=)?([a-z0-9_-]+)`)

type Greenhouse struct {
	fetcher *Fetcher
	baseURL string
}

func NewGreenhouse(fetcher *Fetcher) *Greenhouse {
	return &Greenhouse{fetcher: fetcher, baseURL: "https://boards-api.greenhouse.io"}
}

func (g *Greenhouse) ATS() atsenum.ATS { return atsenum.GREENHOUSE }

func (g *Greenhouse) Detect(careersURL string) (string, bool) {
	if m := greenhouseURL.FindStringSubmatch(careersURL); m != nil && m[1] != "embed" {
		return m[1], true
	}

	if u, err := url.Parse(careersURL); err == nil {
		if forParam := u.Query().Get("for"); forParam != "" && greenhouseURL.MatchString(u.Host+u.Path) {
			return forParam, true
		}
	}

	return "", false
}

type greenhouseResponse struct {
	Jobs []struct {
		Id             int64  `json:"id"`
		Title          string `json:"title"`
		AbsoluteURL    string `json:"absolute_url"`
		UpdatedAt      string `json:"updated_at"`
		FirstPublished string `json:"first_published"`
		Content        string `json:"content"`
		Location       struct {
			Name string `json:"name"`
		} `json:"location"`
		Offices []struct {
			Name string `json:"name"`
		} `json:"offices"`
		Departments []struct {
			Name string `json:"name"`
		} `json:"departments"`
	} `json:"jobs"`
}

func (g *Greenhouse) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	var resp greenhouseResponse
	if err := g.fetcher.GetJSON(ctx, fmt.Sprintf("%s/v1/boards/%s/jobs?content=true", g.baseURL, url.PathEscape(token)), &resp); err != nil {
		return nil, err
	}

	records := make([]JobRecord, 0, len(resp.Jobs))

	for _, j := range resp.Jobs {
		jd := HTMLToText(j.Content)

		locations := []string{j.Location.Name}
		for _, o := range j.Offices {
			locations = append(locations, o.Name)
		}

		department := ""
		if len(j.Departments) > 0 {
			department = j.Departments[0].Name
		}

		posted := parseTime([]string{time.RFC3339}, j.FirstPublished)
		if posted == nil {
			posted = parseTime([]string{time.RFC3339}, j.UpdatedAt)
		}

		records = append(records, JobRecord{
			ExternalId:     strconv.FormatInt(j.Id, 10),
			Title:          j.Title,
			Department:     department,
			Locations:      uniqueNonEmpty(locations...),
			WorkMode:       guessWorkMode("", j.Location.Name, j.Title),
			ExperienceText: findExperience(jd),
			PostedAt:       posted,
			JdText:         jd,
			ApplyURL:       j.AbsoluteURL,
		})
	}

	return records, nil
}

func boardToken(company entity.Company) (string, error) {
	if company.BoardToken == nil || *company.BoardToken == "" {
		return "", fmt.Errorf("company %s has no board token", company.Name)
	}

	return *company.BoardToken, nil
}

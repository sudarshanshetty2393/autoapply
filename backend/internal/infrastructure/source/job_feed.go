package source

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// JobFeed reads the XML job feed a company's own careers site publishes for job sites (Caterpillar, Fidelity): every
// job with its description in one request. The board token is the feed's address without https://.
type JobFeed struct {
	fetcher   *Fetcher
	country   string
	baseURLFn func(token string) string // tests point this at a local server
}

func NewJobFeed(fetcher *Fetcher, country string) *JobFeed {
	return &JobFeed{fetcher: fetcher, country: country, baseURLFn: func(token string) string { return "https://" + token }}
}

func (f *JobFeed) ATS() atsenum.ATS { return atsenum.JOB_FEED }

// Detect: a careers page's address doesn't show its feed; these sites come from the seed list.
func (f *JobFeed) Detect(string) (string, bool) { return "", false }

type jobFeedList struct {
	Jobs []struct {
		Title       string `xml:"title"`
		Date        string `xml:"date"`
		Id          string `xml:"requisitionid"`
		URL         string `xml:"url"`
		City        string `xml:"city"`
		State       string `xml:"state"`
		Country     string `xml:"country"`
		Description string `xml:"description"`
		Category    string `xml:"category"`
		Experience  string `xml:"experience"`
		RemoteType  string `xml:"remotetype"`
	} `xml:"job"`
}

func (f *JobFeed) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	feed := f.baseURLFn(token)
	body, _, err := f.fetcher.get(ctx, feed, "application/xml")
	if err != nil {
		return nil, err
	}
	var list jobFeedList
	if err := xml.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("decoding %s: %w", feed, err)
	}

	records := []JobRecord{}
	at := map[string]int{}
	for _, j := range list.Jobs {
		country := strings.TrimSpace(j.Country)
		if country == "IN" { // alone it is also Indiana
			country = "India"
		}
		location := joinPlace(j.City, j.State, country)
		if j.Id == "" || f.country != "" && !inCountry(location, f.country) {
			continue
		}
		// a job in several cities is listed once for each
		if i, ok := at[j.Id]; ok {
			records[i].Locations = uniqueNonEmpty(append(records[i].Locations, location)...)
			continue
		}

		text := HTMLToText(j.Description)
		experience := strings.TrimSpace(j.Experience)
		if experience == "" {
			experience = findExperience(text)
		}
		at[j.Id] = len(records)
		records = append(records, JobRecord{
			ExternalId:     j.Id,
			Title:          strings.TrimSpace(j.Title),
			Department:     strings.TrimSpace(j.Category),
			Locations:      uniqueNonEmpty(location),
			WorkMode:       guessWorkMode(strings.TrimSpace(j.RemoteType), location, j.Title),
			ExperienceText: experience,
			PostedAt:       parseTime([]string{time.RFC1123, time.RFC1123Z}, strings.TrimSpace(j.Date)),
			JdText:         text,
			ApplyURL:       strings.TrimSpace(j.URL),
		})
	}

	return records, nil
}

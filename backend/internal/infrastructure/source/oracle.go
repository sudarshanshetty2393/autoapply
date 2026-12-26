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

// oracleURL: https://{pod}.fa.{dc}.oraclecloud.com/hcmUI/CandidateExperience/en/sites/{site}; the board token is
// "{host}/{site}".
var oracleURL = regexp.MustCompile(
	`(?i)^https?://([a-z0-9-]+\.fa\.[a-z0-9-]+\.oraclecloud\.com)/hcmUI/CandidateExperience/[a-z-]+/sites/([a-z0-9_]+)`)

// finderEscaper escapes a finder value but keeps its ; , = separators, which Oracle reads literally.
var finderEscaper = strings.NewReplacer(" ", "%20", `"`, "%22", "&", "%26", "#", "%23", "+", "%2B")

const (
	oraclePageSize = 25
	oracleMaxPages = 200
	oracleAPI      = "/hcmRestApi/resources/latest"
)

// Oracle reads careers sites on Oracle Recruiting Cloud (Oracle and others). Its public candidate API lists jobs
// with a short summary only, so each new job's page is one more request (IncrementalSource, like Workday).
type Oracle struct {
	fetcher   *Fetcher
	maxNew    int
	country   string
	baseURLFn func(host string) string // tests point this at a local server
}

func NewOracle(fetcher *Fetcher, maxNewPerCrawl int, country string) *Oracle {
	return &Oracle{
		fetcher: fetcher, maxNew: maxNewPerCrawl, country: country,
		baseURLFn: func(host string) string { return "https://" + host },
	}
}

func (o *Oracle) ATS() atsenum.ATS { return atsenum.ORACLE_HCM }

func (o *Oracle) Detect(careersURL string) (string, bool) {
	m := oracleURL.FindStringSubmatch(careersURL)
	if m == nil {
		return "", false
	}

	return strings.ToLower(m[1]) + "/" + m[2], true
}

type oracleList struct {
	Items []struct {
		TotalJobsCount  int `json:"TotalJobsCount"`
		RequisitionList []struct {
			Id                 string `json:"Id"`
			Title              string `json:"Title"`
			PostedDate         string `json:"PostedDate"`
			PrimaryLocation    string `json:"PrimaryLocation"`
			WorkplaceType      string `json:"WorkplaceType"`
			SecondaryLocations []struct {
				Name string `json:"Name"`
			} `json:"secondaryLocations"`
		} `json:"requisitionList"`
	} `json:"items"`
}

type oracleDetail struct {
	Items []struct {
		Category                    string `json:"Category"`
		ExternalPostedStartDate     string `json:"ExternalPostedStartDate"`
		ExternalDescriptionStr      string `json:"ExternalDescriptionStr"`
		ExternalResponsibilitiesStr string `json:"ExternalResponsibilitiesStr"`
		ExternalQualificationsStr   string `json:"ExternalQualificationsStr"`
	} `json:"items"`
}

func (o *Oracle) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	return o.FetchJobsKnowing(ctx, company, nil)
}

func (o *Oracle) FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	host, site, ok := strings.Cut(token, "/")
	if !ok || host == "" || site == "" {
		return nil, fmt.Errorf("%w: oracle board %q should look like acme.fa.us2.oraclecloud.com/CX_1", ErrNotFound, token)
	}

	base := o.baseURLFn(host)
	records := []JobRecord{}
	offset, fetched, paused := 0, 0, false

	for range oracleMaxPages {
		var list oracleList
		if err := o.fetcher.GetJSON(ctx, base+oracleAPI+"/recruitingCEJobRequisitions?"+o.listQuery(site, offset), &list); err != nil {
			if len(records) > 0 && o.fetcher.StopsCrawl(ctx, err) {
				return records, fmt.Errorf("%w: %d jobs listed: %w", ErrPartialList, offset, err)
			}
			return nil, err
		}
		if len(list.Items) == 0 || len(list.Items[0].RequisitionList) == 0 {
			break
		}

		page := list.Items[0]
		for _, j := range page.RequisitionList {
			locations := []string{j.PrimaryLocation}
			for _, l := range j.SecondaryLocations {
				locations = append(locations, l.Name)
			}

			record := JobRecord{
				ExternalId: j.Id,
				Title:      j.Title,
				Locations:  uniqueNonEmpty(locations...),
				WorkMode:   guessWorkMode(j.WorkplaceType, append(locations, j.Title)...),
				PostedAt:   parseTime([]string{time.DateOnly}, j.PostedDate),
				ApplyURL:   fmt.Sprintf("%s/hcmUI/CandidateExperience/en/sites/%s/job/%s", base, site, url.PathEscape(j.Id)),
			}

			switch {
			case known[j.Id]:
				record.KeepStoredDetails = true
			case !paused && fetched < o.maxNew && o.fetcher.HasTimeForDetails(ctx):
				fetched++
				if err := o.addDetails(ctx, base, site, &record); err != nil {
					if o.fetcher.StopsCrawl(ctx, err) {
						paused = true
						continue
					}
					return nil, err
				}
			default:
				continue // a new job past this crawl's budget: read it on a later crawl
			}

			records = append(records, record)
		}

		offset += len(page.RequisitionList)
		if offset >= page.TotalJobsCount {
			break
		}
	}

	return records, nil
}

// listQuery builds the finder; its parameters are joined with commas inside one query value.
func (o *Oracle) listQuery(site string, offset int) string {
	finder := fmt.Sprintf("findReqs;siteNumber=%s,limit=%d,offset=%d,sortBy=POSTING_DATES_DESC", site, oraclePageSize, offset)
	if o.country != "" {
		finder += ",location=" + o.country
	}

	return "onlyData=true&expand=requisitionList.secondaryLocations&finder=" + finderEscaper.Replace(finder)
}

func (o *Oracle) addDetails(ctx context.Context, base, site string, r *JobRecord) error {
	var d oracleDetail
	finder := finderEscaper.Replace(fmt.Sprintf(`ById;Id="%s",siteNumber=%s`, r.ExternalId, site))
	endpoint := base + oracleAPI + "/recruitingCEJobRequisitionDetails?expand=all&onlyData=true&finder=" + finder
	if err := o.fetcher.GetJSON(ctx, endpoint, &d); err != nil {
		return err
	}
	if len(d.Items) == 0 {
		return nil
	}

	info := d.Items[0]
	parts := []string{HTMLToText(info.ExternalDescriptionStr)}
	if info.ExternalResponsibilitiesStr != "" {
		parts = append(parts, "Responsibilities\n"+HTMLToText(info.ExternalResponsibilitiesStr))
	}
	if info.ExternalQualificationsStr != "" {
		parts = append(parts, "Qualifications\n"+HTMLToText(info.ExternalQualificationsStr))
	}

	r.JdText = CleanText(strings.Join(parts, "\n\n"))
	r.Department = info.Category
	r.ExperienceText = findExperience(r.JdText)
	if t := parseTime([]string{time.RFC3339}, info.ExternalPostedStartDate); t != nil {
		r.PostedAt = t
	}

	return nil
}

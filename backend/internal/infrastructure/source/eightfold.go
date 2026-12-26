package source

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// eightfoldURL: an Eightfold careers site names its company with ?domain=, e.g.
// https://careers.qualcomm.com/careers?domain=qualcomm.com; the board token is "{host}/{domain}".
var eightfoldURL = regexp.MustCompile(`(?i)^https?://([a-z0-9.-]+)/careers[^?#]*\?(?:[^#]*&)?domain=([a-z0-9.-]+)`)

const (
	eightfoldPageSize = 10 // the new search API always pages by 10
	eightfoldMaxPages = 100
)

// Eightfold reads careers sites hosted on Eightfold (Qualcomm, Micron, Vodafone, HP, Netflix…). Sites use one of
// two public APIs: the newer "pcsx" search or the older "apply/v2" one; the list has no descriptions, so each new
// job's page is one more request (IncrementalSource, like Workday).
type Eightfold struct {
	fetcher   *Fetcher
	maxNew    int
	country   string
	baseURLFn func(host string) string // tests point this at a local server
}

func NewEightfold(fetcher *Fetcher, maxNewPerCrawl int, country string) *Eightfold {
	return &Eightfold{
		fetcher: fetcher, maxNew: maxNewPerCrawl, country: country,
		baseURLFn: func(host string) string { return "https://" + host },
	}
}

func (e *Eightfold) ATS() atsenum.ATS { return atsenum.EIGHTFOLD }

func (e *Eightfold) Detect(careersURL string) (string, bool) {
	m := eightfoldURL.FindStringSubmatch(careersURL)
	if m == nil {
		return "", false
	}

	return strings.ToLower(m[1]) + "/" + strings.ToLower(m[2]), true
}

// eightfoldId: the APIs send ids as numbers or strings.
type eightfoldId string

func (id *eightfoldId) UnmarshalJSON(b []byte) error {
	*id = eightfoldId(strings.Trim(string(b), `"`))
	return nil
}

// eightfoldPosition is one listed job in either API's shape.
type eightfoldPosition struct {
	id         string
	name       string
	locations  []string
	department string
	posted     float64
	url        string
	workOption string
}

type eightfoldPcsxList struct {
	Data struct {
		Count     int `json:"count"`
		Positions []struct {
			Id                 eightfoldId `json:"id"`
			Name               string      `json:"name"`
			Locations          []string    `json:"locations"`
			Department         string      `json:"department"`
			PostedTs           float64     `json:"postedTs"`
			CreationTs         float64     `json:"creationTs"`
			PositionURL        string      `json:"positionUrl"`
			WorkLocationOption string      `json:"workLocationOption"`
		} `json:"positions"`
	} `json:"data"`
}

type eightfoldV2List struct {
	Count     int `json:"count"`
	Positions []struct {
		Id                   eightfoldId `json:"id"`
		Name                 string      `json:"name"`
		Locations            []string    `json:"locations"`
		Department           string      `json:"department"`
		TCreate              float64     `json:"t_create"`
		CanonicalPositionURL string      `json:"canonicalPositionUrl"`
		WorkLocationOption   string      `json:"work_location_option"`
	} `json:"positions"`
}

func (e *Eightfold) FetchJobs(ctx context.Context, company entity.Company) ([]JobRecord, error) {
	return e.FetchJobsKnowing(ctx, company, nil)
}

func (e *Eightfold) FetchJobsKnowing(ctx context.Context, company entity.Company, known map[string]bool) ([]JobRecord, error) {
	token, err := boardToken(company)
	if err != nil {
		return nil, err
	}

	host, domain, ok := strings.Cut(token, "/")
	if !ok || host == "" || domain == "" {
		return nil, fmt.Errorf("%w: eightfold board %q should look like careers.acme.com/acme.com", ErrNotFound, token)
	}

	base := e.baseURLFn(host)

	positions, pcsx, err := e.list(ctx, base, domain)
	partial := err != nil && len(positions) > 0
	if err != nil && !partial {
		return nil, err
	}

	records := []JobRecord{}
	fetched, paused := 0, partial // a site that stopped answering isn't asked for job pages either

	for _, p := range positions {
		record := JobRecord{
			ExternalId: p.id,
			Title:      p.name,
			Department: p.department,
			Locations:  uniqueNonEmpty(p.locations...),
			WorkMode:   guessWorkMode(p.workOption, append(append([]string{}, p.locations...), p.name)...),
			PostedAt:   unixTime(p.posted),
			ApplyURL:   p.url,
		}
		if !strings.HasPrefix(record.ApplyURL, "http") {
			record.ApplyURL = base + record.ApplyURL
		}

		switch {
		case known[p.id]:
			record.KeepStoredDetails = true
		case !paused && fetched < e.maxNew && e.fetcher.HasTimeForDetails(ctx):
			fetched++
			text, err := e.description(ctx, base, domain, p.id, pcsx)
			if err != nil && e.fetcher.StopsCrawl(ctx, err) {
				paused = true
				continue
			}
			if err != nil {
				return nil, err
			}
			record.JdText, record.ExperienceText = text, findExperience(text)
		default:
			continue // a new job past this crawl's budget: read it on a later crawl
		}

		records = append(records, record)
	}

	if partial {
		return records, fmt.Errorf("%w: %d jobs listed: %w", ErrPartialList, len(positions), err)
	}

	return records, nil
}

// list reads the jobs from the one of the two APIs the site answers; the newer one (pcsx) is tried first. Jobs that come
// with an error are the ones read before the site stopped answering.
func (e *Eightfold) list(ctx context.Context, base, domain string) (positions []eightfoldPosition, pcsx bool, err error) {
	positions, err = e.listPcsx(ctx, base, domain)
	if err == nil || len(positions) > 0 || e.fetcher.StopsCrawl(ctx, err) {
		return positions, true, err
	}

	older, olderErr := e.listV2(ctx, base, domain)
	if olderErr != nil {
		return nil, true, err
	}

	return older, false, nil
}

// listPcsx reads the list. When the site stops answering part way, the jobs read until then come with the error.
func (e *Eightfold) listPcsx(ctx context.Context, base, domain string) ([]eightfoldPosition, error) {
	positions := []eightfoldPosition{}

	for page := range eightfoldMaxPages {
		var list eightfoldPcsxList
		query := url.Values{"domain": {domain}, "query": {""}, "location": {e.country}, "start": {strconv.Itoa(page * eightfoldPageSize)}}
		if err := e.fetcher.GetJSON(ctx, base+"/api/pcsx/search?"+query.Encode(), &list); err != nil {
			if e.fetcher.StopsCrawl(ctx, err) {
				return positions, err
			}
			return nil, err
		}

		for _, p := range list.Data.Positions {
			posted := p.PostedTs
			if posted <= 0 {
				posted = p.CreationTs
			}
			positions = append(positions, eightfoldPosition{
				id: string(p.Id), name: p.Name, locations: p.Locations, department: p.Department,
				posted: posted, url: p.PositionURL, workOption: p.WorkLocationOption,
			})
		}

		if len(list.Data.Positions) < eightfoldPageSize || len(positions) >= list.Data.Count {
			break
		}
	}

	return positions, nil
}

func (e *Eightfold) listV2(ctx context.Context, base, domain string) ([]eightfoldPosition, error) {
	positions := []eightfoldPosition{}

	for page := range eightfoldMaxPages {
		var list eightfoldV2List
		query := url.Values{
			"domain": {domain}, "location": {e.country},
			"start": {strconv.Itoa(page * eightfoldPageSize)}, "num": {strconv.Itoa(eightfoldPageSize)},
		}
		if err := e.fetcher.GetJSON(ctx, base+"/api/apply/v2/jobs?"+query.Encode(), &list); err != nil {
			return nil, err
		}

		for _, p := range list.Positions {
			positions = append(positions, eightfoldPosition{
				id: string(p.Id), name: p.Name, locations: p.Locations, department: p.Department,
				posted: p.TCreate, url: p.CanonicalPositionURL, workOption: p.WorkLocationOption,
			})
		}

		if len(list.Positions) < eightfoldPageSize || len(positions) >= list.Count {
			break
		}
	}

	return positions, nil
}

func (e *Eightfold) description(ctx context.Context, base, domain, id string, pcsx bool) (string, error) {
	if pcsx {
		var d struct {
			Data struct {
				JobDescription string `json:"jobDescription"`
			} `json:"data"`
		}
		query := url.Values{"position_id": {id}, "domain": {domain}, "hl": {"en"}}
		if err := e.fetcher.GetJSON(ctx, base+"/api/pcsx/position_details?"+query.Encode(), &d); err != nil {
			return "", err
		}
		return HTMLToText(d.Data.JobDescription), nil
	}

	var d struct {
		JobDescription string `json:"job_description"`
	}
	if err := e.fetcher.GetJSON(ctx, base+"/api/apply/v2/jobs/"+url.PathEscape(id)+"?domain="+url.QueryEscape(domain), &d); err != nil {
		return "", err
	}

	return HTMLToText(d.JobDescription), nil
}

func unixTime(seconds float64) *time.Time {
	if seconds <= 0 {
		return nil
	}

	t := time.Unix(int64(seconds), 0).UTC()

	return &t
}

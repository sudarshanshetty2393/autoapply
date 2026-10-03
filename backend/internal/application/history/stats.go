package history

import (
	"context"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// timezone names are letters, digits, "_", "/", "+" and "-" only; anything else is not put in SQL
var safeTimezone = regexp.MustCompile(`^[A-Za-z0-9_/+-]+$`)

// GetStats: applications per day, response rate per resume and per company tier (requirements §7).
func (s *historyService) GetStats(ctx context.Context, userId string, req StatsRequest) (StatsResponse, httperror.AppError) {
	days := req.Days
	if days < 1 {
		days = s.settings.StatsDays
	}

	dryRun := req.DryRun == "true"
	since := s.now().Add(-time.Duration(days) * hoursPerDay * time.Hour)

	loc, err := s.location(ctx, userId)
	if err != nil {
		return StatsResponse{}, err
	}

	tz := loc.String()
	if !safeTimezone.MatchString(tz) {
		tz = "UTC"
	}

	repo := s.repo.ApplicationRepository

	perDay, err := repo.CountBy(ctx, userId, "to_char(a.applied_at AT TIME ZONE '"+tz+"', 'YYYY-MM-DD')", since, dryRun, nil)
	if err != nil {
		return StatsResponse{}, err
	}

	perResume, err := repo.CountBy(ctx, userId, "a.resume_id", since, dryRun, nil)
	if err != nil {
		return StatsResponse{}, err
	}

	perTier, err := repo.CountBy(ctx, userId, "a.tier::text", since, dryRun, nil)
	if err != nil {
		return StatsResponse{}, err
	}

	names, err := s.resumeNames(ctx, userId)
	if err != nil {
		return StatsResponse{}, err
	}

	resp := StatsResponse{Days: days, DryRun: dryRun, PerDay: []DayCount{}, PerResume: []RateRow{}, PerTier: []RateRow{}}

	for _, r := range perDay {
		resp.PerDay = append(resp.PerDay, DayCount{Date: r.Key, Count: r.Total})
		resp.Total += r.Total
		resp.Responded += r.Responded
	}
	resp.ResponseRate = rate(resp.Responded, resp.Total)

	for _, r := range perResume {
		name, ok := names[r.Key]
		if !ok {
			name = deletedResume
		}
		resp.PerResume = append(resp.PerResume, toRate(r, name))
	}

	for _, r := range perTier {
		resp.PerTier = append(resp.PerTier, toRate(r, "Tier "+r.Key))
	}

	return resp, nil
}

func (s *historyService) resumeNames(ctx context.Context, userId string) (map[string]string, httperror.AppError) {
	resumes, err := s.repo.ResumeRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	names := make(map[string]string, len(resumes))
	for _, r := range resumes {
		names[r.ID] = r.Name
	}

	return names, nil
}

func toRate(r repository.CountRow, name string) RateRow {
	return RateRow{Key: r.Key, Name: name, Total: r.Total, Responded: r.Responded, ResponseRate: rate(r.Responded, r.Total)}
}

// rate is a percentage with one decimal.
func rate(part int64, total int64) float64 {
	if total == 0 {
		return 0
	}

	return math.Round(float64(part)/float64(total)*percent*tenths) / tenths
}

// ExportCSV returns the filtered history as CSV rows (header first), newest first.
func (s *historyService) ExportCSV(ctx context.Context, userId string, req ListApplicationsRequest) ([][]string, httperror.AppError) {
	filter, err := s.filterOf(ctx, userId, req)
	if err != nil {
		return nil, err
	}
	filter.Limit = s.settings.MaxExportRows

	rows, _, err := s.repo.ApplicationRepository.List(ctx, filter, nil)
	if err != nil {
		return nil, err
	}

	loc, err := s.location(ctx, userId)
	if err != nil {
		return nil, err
	}

	out := [][]string{{
		"applied_at", "company", "role", "location", "status", "dry_run", "origin", "match_score", "resume", "resume_version",
		"ctc_listed", "ctc_estimate_lpa", "source", "apply_url",
	}}

	for _, r := range rows {
		out = append(out, []string{
			r.AppliedAt.In(loc).Format("2006-01-02 15:04"), r.CompanyName, r.JobTitle, r.Locations, string(r.Status),
			strconv.FormatBool(r.IsDryRun), string(r.Origin), floatText(r.MatchScore), r.ResumeName, strconv.Itoa(r.VersionNo),
			text(r.CtcListed), floatText(r.CtcEstimateLpa), string(r.Source), r.ApplyURL,
		})
	}

	return out, nil
}

func floatText(v *float64) string {
	if v == nil {
		return ""
	}

	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func text(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}

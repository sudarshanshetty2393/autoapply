// Package dashboard gathers everything the dashboard shows in one call.
package dashboard

import (
	"context"
	"regexp"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const (
	hoursPerDay      = 24
	maxOpenQuestions = 1000
	dateLayout       = "2006-01-02"
)

// timezone names that are safe to put in SQL
var safeTimezone = regexp.MustCompile(`^[A-Za-z0-9_/+-]+$`)

type DashboardService interface {
	Get(ctx context.Context, userId string) (DashboardResponse, httperror.AppError)
}

type dashboardService struct {
	repo     repository.Repository
	controls control.ControlService
	plans    plan.Gate
	settings Settings
	now      func() time.Time
}

func NewDashboardService(
	repo repository.Repository, controls control.ControlService, plans plan.Gate, settings Settings,
) DashboardService {
	return &dashboardService{repo: repo, controls: controls, plans: plans, settings: settings, now: time.Now}
}

func (s *dashboardService) Get(ctx context.Context, userId string) (DashboardResponse, httperror.AppError) {
	var resp DashboardResponse

	// the stored controls give the time zone; the full switch status (several queries) then runs alongside the rest
	stored, err := s.repo.UserControlsRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return resp, err
	}

	var p common.Parallel
	timezone := ""
	if stored == nil {
		// first visit: GetControls creates the row, so it runs first
		if resp.Controls, err = s.controls.GetControls(ctx, userId); err != nil {
			return resp, err
		}
		timezone = resp.Controls.Timezone
	} else {
		resp.NextApplyAt, timezone = stored.NextApplyAt, stored.Timezone
		p.Go(func() (err httperror.AppError) { resp.Controls, err = s.controls.GetControls(ctx, userId); return })
	}

	loc, locErr := time.LoadLocation(timezone)
	if locErr != nil {
		loc = time.UTC
	}
	local := s.now().In(loc)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	p.Go(func() (err httperror.AppError) { resp.Today, err = s.today(ctx, userId, midnight); return })
	p.Go(func() (err httperror.AppError) { resp.Waiting, resp.Review, err = s.waiting(ctx, userId); return })
	p.Go(func() (err httperror.AppError) { resp.Queue, err = s.queue(ctx, userId); return })
	p.Go(func() (err httperror.AppError) { resp.Days, err = s.days(ctx, userId, midnight, loc); return })
	p.Go(func() (err httperror.AppError) { resp.Recent, err = s.recent(ctx, userId); return })

	return resp, p.Wait()
}

func (s *dashboardService) today(ctx context.Context, userId string, since time.Time) (Today, httperror.AppError) {
	var t Today

	count := func(dryRun bool, into *int64) func() httperror.AppError {
		return func() (err httperror.AppError) {
			filter := repository.ApplicationFilter{UserId: userId, From: &since, DryRun: &dryRun, Limit: 1}
			_, *into, err = s.repo.ApplicationRepository.List(ctx, filter, nil)
			return err
		}
	}

	var p common.Parallel
	p.Go(count(false, &t.Applied))
	p.Go(count(true, &t.DryRuns))
	p.Go(func() (err httperror.AppError) {
		t.Matched, err = s.repo.UserJobMatchRepository.CountCreatedSince(ctx, userId, since, nil)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		t.Failed, err = s.repo.ApplyAttemptRepository.CountByStatusSince(ctx, userId, attemptstatusenum.FAILED, since, nil)
		return err
	})

	return t, p.Wait()
}

func (s *dashboardService) waiting(ctx context.Context, userId string) (Waiting, []ReviewMatch, httperror.AppError) {
	var (
		w      Waiting
		review []repository.MatchRow
		p      common.Parallel
	)

	p.Go(func() (err httperror.AppError) {
		review, w.Review, err = s.repo.UserJobMatchRepository.List(ctx, repository.MatchFilter{
			UserId: userId, Statuses: []matchstatusenum.MatchStatus{matchstatusenum.REVIEW}, Limit: s.settings.ListItems,
		}, nil)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		_, w.Queued, err = s.repo.UserJobMatchRepository.List(ctx, repository.MatchFilter{
			UserId: userId, Statuses: []matchstatusenum.MatchStatus{matchstatusenum.QUEUED}, Limit: 1,
		}, nil)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		w.Queue, err = s.repo.ManualApplyRepository.CountPending(ctx, userId, nil)
		return err
	})
	p.Go(func() httperror.AppError {
		questions, err := s.repo.UnansweredQuestionRepository.List(ctx, userId, questionstatusenum.OPEN, maxOpenQuestions, nil)
		w.Questions = int64(len(questions))
		return err
	})
	if err := p.Wait(); err != nil {
		return w, nil, err
	}

	matches := make([]ReviewMatch, 0, len(review))
	jobIds := make([]string, 0, len(review))
	for _, m := range review {
		jobIds = append(jobIds, m.JobId)
	}
	opened, err := s.plans.Opened(ctx, userId, featureenum.MATCH_VIEWS, jobIds)
	if err != nil {
		return w, nil, err
	}
	for _, m := range review {
		if !opened.Has(m.JobId) {
			matches = append(matches, ReviewMatch{
				Id: m.ID, Locked: true, Kind: plan.KindOf(m.JobKinds, m.JobSoftware), Cities: plan.CityLabels(m.JobCities),
			})
			continue
		}
		matches = append(matches, ReviewMatch{
			Id: m.ID, Company: m.CompanyName, Title: m.JobTitle, Score: m.Score, Reason: m.Reason, Cities: []string{},
		})
	}

	return w, matches, nil
}

func (s *dashboardService) queue(ctx context.Context, userId string) ([]QueueEntry, httperror.AppError) {
	rows, _, err := s.repo.ManualApplyRepository.List(ctx, repository.ManualApplyFilter{
		UserId: userId, Statuses: []manualstatusenum.ManualStatus{manualstatusenum.PENDING}, Limit: s.settings.ListItems,
	}, nil)
	if err != nil {
		return nil, err
	}

	entries := make([]QueueEntry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, QueueEntry{Id: r.ID, Company: r.CompanyName, Title: r.JobTitle, Reason: r.Reason, At: r.CreatedAt})
	}

	return entries, nil
}

// days returns one entry per day for the chart, oldest first, including days with nothing.
func (s *dashboardService) days(ctx context.Context, userId string, midnight time.Time, loc *time.Location) ([]Day, httperror.AppError) {
	since := midnight.AddDate(0, 0, -(s.settings.ChartDays - 1))
	tz := loc.String()
	if !safeTimezone.MatchString(tz) {
		tz = "UTC"
	}
	expr := "to_char(a.applied_at AT TIME ZONE '" + tz + "', 'YYYY-MM-DD')"

	var (
		real, dry []repository.CountRow
		p         common.Parallel
	)
	p.Go(func() (err httperror.AppError) {
		real, err = s.repo.ApplicationRepository.CountBy(ctx, userId, expr, since, false, nil)
		return err
	})
	p.Go(func() (err httperror.AppError) {
		dry, err = s.repo.ApplicationRepository.CountBy(ctx, userId, expr, since, true, nil)
		return err
	})
	if err := p.Wait(); err != nil {
		return nil, err
	}

	byDate := map[string]*Day{}
	days := make([]Day, s.settings.ChartDays)
	for i := range days {
		d := since.AddDate(0, 0, i).Format(dateLayout)
		days[i] = Day{Date: d}
		byDate[d] = &days[i]
	}
	for _, r := range real {
		if d, ok := byDate[r.Key]; ok {
			d.Applied = r.Total
		}
	}
	for _, r := range dry {
		if d, ok := byDate[r.Key]; ok {
			d.DryRuns = r.Total
		}
	}

	return days, nil
}

func (s *dashboardService) recent(ctx context.Context, userId string) ([]RecentApplication, httperror.AppError) {
	rows, _, err := s.repo.ApplicationRepository.List(ctx, repository.ApplicationFilter{UserId: userId, Limit: s.settings.ListItems}, nil)
	if err != nil {
		return nil, err
	}

	recent := make([]RecentApplication, 0, len(rows))
	for _, r := range rows {
		recent = append(recent, RecentApplication{
			Id: r.ID, Company: r.CompanyName, Title: r.JobTitle, IsDryRun: r.IsDryRun, Origin: r.Origin, Status: r.Status, AppliedAt: r.AppliedAt,
		})
	}

	return recent, nil
}

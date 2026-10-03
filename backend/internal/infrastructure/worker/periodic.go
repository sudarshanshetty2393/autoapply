package worker

import (
	"time"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// LoadPeriodicJobs lists the scheduled jobs; each interval comes from env.
func LoadPeriodicJobs(c *config.Config) []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Crawl.SchedulerMinutes)*time.Minute),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.CrawlDueCompaniesArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindCrawlDueCompanies, RunOnStart: true},
		),
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Apply.SchedulerMinutes)*time.Minute),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.ApplyNextArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindApplyNext, RunOnStart: true},
		),
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Notify.SummaryCheckMinutes)*time.Minute),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.DailySummaryArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindDailySummary, RunOnStart: true},
		),
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Cleanup.IntervalHours)*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.CleanupArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindCleanup, RunOnStart: true},
		),
	}
}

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
		// on start too, so a new form handler takes MANUAL companies back to AUTO right after a deploy
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Crawl.ApplyModeRecheckHours)*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.RecheckApplyModesArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindRecheckApplyModes, RunOnStart: true},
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
		// on start too, so resumes uploaded before the AI read them are read right after a deploy
		river.NewPeriodicJob(
			river.PeriodicInterval(time.Duration(c.Resume.DescribeMinutes)*time.Minute),
			func() (river.JobArgs, *river.InsertOpts) {
				return queue.DescribeResumesArgs{}, &river.InsertOpts{MaxAttempts: 1}
			},
			&river.PeriodicJobOpts{ID: queue.KindDescribeResumes, RunOnStart: true},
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

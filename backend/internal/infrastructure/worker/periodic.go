package worker

import (
	"time"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// periodicSpec is one scheduled job: its kind, how often it runs, and the job to queue.
type periodicSpec struct {
	kind     string
	interval time.Duration
	args     func() (river.JobArgs, *river.InsertOpts)
}

// periodicSpecs lists the scheduled jobs; each interval comes from env.
func periodicSpecs(c *config.Config) []periodicSpec {
	once := func(args river.JobArgs) func() (river.JobArgs, *river.InsertOpts) {
		return func() (river.JobArgs, *river.InsertOpts) { return args, &river.InsertOpts{MaxAttempts: 1} }
	}

	return []periodicSpec{
		{queue.KindCrawlDueCompanies, time.Duration(c.Crawl.SchedulerMinutes) * time.Minute, once(queue.CrawlDueCompaniesArgs{})},
		// so a new form handler takes MANUAL companies back to AUTO soon after a deploy
		{queue.KindRecheckApplyModes, time.Duration(c.Crawl.ApplyModeRecheckHours) * time.Hour, once(queue.RecheckApplyModesArgs{})},
		{queue.KindApplyNext, time.Duration(c.Apply.SchedulerMinutes) * time.Minute, once(queue.ApplyNextArgs{})},
		{queue.KindDailySummary, time.Duration(c.Notify.SummaryCheckMinutes) * time.Minute, once(queue.DailySummaryArgs{})},
		{queue.KindFollowAlerts, time.Duration(c.Notify.FollowedMinutes) * time.Minute, once(queue.FollowAlertsArgs{})},
		// so resumes uploaded before the AI read them are read soon after a deploy
		{queue.KindDescribeResumes, time.Duration(c.Resume.DescribeMinutes) * time.Minute, once(queue.DescribeResumesArgs{})},
		// so jobs stored before facts were kept show in Find jobs soon after a deploy
		{queue.KindReadJobFacts, time.Duration(c.Crawl.FactsMinutes) * time.Minute, once(queue.ReadJobFactsArgs{})},
		{queue.KindSettlePayments, time.Duration(c.Payment.SettleMinutes) * time.Minute, once(queue.SettlePaymentsArgs{})},
		{queue.KindCleanup, time.Duration(c.Cleanup.IntervalHours) * time.Hour, once(queue.CleanupArgs{})},
	}
}

// LoadPeriodicJobs is the schedule for a worker that runs all the time (WORKER_BURSTMINUTES=0): River runs each job on
// start and then at its interval. In bursts, runBursts queues what is due itself (periodic_runs).
func LoadPeriodicJobs(c *config.Config) []*river.PeriodicJob {
	specs := periodicSpecs(c)
	jobs := make([]*river.PeriodicJob, 0, len(specs))
	for _, s := range specs {
		jobs = append(jobs, river.NewPeriodicJob(river.PeriodicInterval(s.interval), s.args,
			&river.PeriodicJobOpts{ID: s.kind, RunOnStart: true}))
	}

	return jobs
}

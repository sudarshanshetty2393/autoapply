package worker

import (
	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

// LoadPeriodicJobs lists the scheduled jobs (crawl, apply pacing, summaries, cleanup).
func LoadPeriodicJobs(_ *config.Config) []*river.PeriodicJob {
	return []*river.PeriodicJob{}
}

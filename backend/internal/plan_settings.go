package internal

import (
	"fmt"
	"strconv"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
)

// newPlanSettings reads the "Free,Pro,Pro+" limits; a wrong one stops the server from starting.
func newPlanSettings(c config.PlanConfig, location *time.Location) (plan.Settings, error) {
	raw := map[featureenum.Feature]string{
		featureenum.JOB_VIEWS: c.JobViews, featureenum.MATCH_VIEWS: c.MatchViews, featureenum.TAILORING: c.Tailoring,
		featureenum.MESSAGES: c.Messages, featureenum.AI_REVIEWS: c.AiReviews, featureenum.JOB_CHECKS: c.JobChecks,
		featureenum.REWORDING: c.Rewording, featureenum.RESUMES: c.Resumes, featureenum.WRITTEN_RESUMES: c.WrittenResumes,
		featureenum.SEARCHES: c.Searches, featureenum.FOLLOWS: c.Follows, featureenum.EXTENSION: c.Extension,
		featureenum.JOB_REVIEW: c.JobReview, featureenum.REFERRALS: c.Referrals, featureenum.SKIPPED_JOBS: c.SkippedJobs,
		featureenum.ALERT_DETAILS: c.AlertDetails, featureenum.TEX_FILE: c.TexFile, featureenum.ADD_COMPANY: c.AddCompany,
		featureenum.JOB_COMPARE: c.JobCompare,
	}
	limits := make(map[featureenum.Feature][]int, len(raw))
	for f, text := range raw {
		for _, part := range common.SplitList(text) {
			n, err := strconv.Atoi(part)
			if err != nil || n < plan.NoLimit {
				return plan.Settings{}, fmt.Errorf("invalid plan limit %q for %s", text, f)
			}
			limits[f] = append(limits[f], n)
		}
		if len(limits[f]) != len(planenum.Ordered) {
			return plan.Settings{}, fmt.Errorf("plan limit %q for %s needs %d numbers: Free,Pro,Pro+", text, f, len(planenum.Ordered))
		}
	}

	return plan.Settings{
		Limits:         limits,
		Tries:          map[featureenum.Feature]int{featureenum.TAILORING: c.TailorTries, featureenum.MESSAGES: c.MessageTries},
		JobViewsPerDay: c.JobViewsPerDay,
		Period:         time.Duration(max(c.PeriodDays, 1)) * 24 * time.Hour,
		MaxDays:        c.MaxDays,
		Location:       location,
	}, nil
}

// Package plantest has the plan settings tests use, with the launch numbers.
package plantest

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const period = 30 * 24 * time.Hour

func Settings() plan.Settings {
	return plan.Settings{
		Limits: map[featureenum.Feature][]int{
			featureenum.JOB_VIEWS: {50, -1, -1}, featureenum.MATCH_VIEWS: {10, -1, -1}, featureenum.TAILORING: {3, 30, 85},
			featureenum.MESSAGES: {0, 10, 30}, featureenum.AI_REVIEWS: {20, 150, 300}, featureenum.JOB_CHECKS: {3, -1, -1},
			featureenum.REWORDING: {0, 30, 60}, featureenum.RESUMES: {1, 5, 5}, featureenum.WRITTEN_RESUMES: {1, 5, 5},
			featureenum.SEARCHES: {1, 3, 5}, featureenum.FOLLOWS: {0, 25, -1}, featureenum.EXTENSION: {0, 1, 1},
			featureenum.JOB_REVIEW: {0, 1, 1}, featureenum.REFERRALS: {0, 11, 25}, featureenum.SKIPPED_JOBS: {0, 1, 1},
			featureenum.ALERT_DETAILS: {0, 1, 1}, featureenum.TEX_FILE: {0, 1, 1}, featureenum.ADD_COMPANY: {0, 1, 1},
			featureenum.JOB_COMPARE: {0, 0, 1},
		},
		Tries:          map[featureenum.Feature]int{featureenum.TAILORING: 2, featureenum.MESSAGES: 3}, //nolint:mnd // the launch numbers
		JobViewsPerDay: 300, Period: period, MaxDays: 366, Location: time.UTC,                          //nolint:mnd // the launch numbers
	}
}

// New is the real plan service on a test database.
func New(tx *gorm.DB) plan.PlanService {
	return With(tx, Settings())
}

// With is the real plan service with settings of the test's own.
func With(tx *gorm.DB, s plan.Settings) plan.PlanService {
	return plan.NewPlanService(repository.NewPlanRepository(tx), &queue.RecordingQueue{}, s)
}

// Give puts a user on a plan that started a day ago.
func Give(t *testing.T, tx *gorm.DB, userId string, p planenum.Plan) {
	t.Helper()
	now := time.Now()
	err := repository.NewPlanRepository(tx).Save(t.Context(), entity.UserPlan{
		UserId: userId, Plan: p, StartsAt: now.Add(-24 * time.Hour), EndsAt: now.Add(period),
	}, nil)
	if err != nil {
		t.Fatal(err.Message)
	}
}

// Only is the settings with one feature limited to n on every plan.
func Only(f featureenum.Feature, n int) plan.Settings {
	s := Settings()
	s.Limits[f] = []int{n, n, n}

	return s
}

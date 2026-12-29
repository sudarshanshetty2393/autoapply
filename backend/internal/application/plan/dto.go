package plan

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
)

// Settings come from PLAN_* env settings.
type Settings struct {
	// Limits by feature, for each plan in planenum.Ordered: NoLimit, 0 (not in the plan) or how many
	Limits map[featureenum.Feature][]int
	// Tries is how often one credit may be used on the same job
	Tries map[featureenum.Feature]int
	// JobViewsPerDay limits opening jobs even with no monthly limit, so the job list can't be copied (0: off)
	JobViewsPerDay int
	Period         time.Duration // credits of a paid plan refill this often
	MaxDays        int           // longest an admin gives a plan for
	Location       *time.Location
}

// FeatureResponse is what the user's plan gives of one feature, and what the next plan with more of it would.
type FeatureResponse struct {
	Feature featureenum.Feature `json:"feature"`
	Limit   int                 `json:"limit"` // -1: no limit, 0: not in the plan
	Used    int                 `json:"used"`  // credits spent this period (only for features that use credits)
	Left    int                 `json:"left"`  // -1: no limit; the extra ones included
	Extra   int                 `json:"extra"` // credits left from packs, spent after the plan's own
	// NextPlan has more of it; "" when no plan does
	NextPlan  planenum.Plan `json:"nextPlan" swaggertype:"string"`
	NextLimit int           `json:"nextLimit"`
	// Limits of every plan, in order: Free, Pro, Pro+ (what the Plans page compares)
	Limits []int `json:"limits"`
}

type PlanResponse struct {
	Plan planenum.Plan `json:"plan"`
	// Everything: an admin's own account, where nothing is locked
	Everything bool       `json:"everything"`
	EndsAt     *time.Time `json:"endsAt" extensions:"x-nullable"` // when a given plan ends
	RefillsAt  time.Time  `json:"refillsAt"`                      // when credits refill
	// Tailoring and message tries on one credit
	TailorTries  int               `json:"tailorTries"`
	MessageTries int               `json:"messageTries"`
	Features     []FeatureResponse `json:"features"`
}

// SetPlanRequest gives a user a plan for some days from now; an empty plan ends the one they have.
type SetPlanRequest struct {
	Plan string `json:"plan,omitempty" validate:"omitempty,oneof=FREE PRO PRO_PLUS"`
	Days int    `json:"days,omitempty" validate:"required_with=Plan,omitempty,gte=1"`
}

// UserPlanResponse is one user's plan, for admins.
type UserPlanResponse struct {
	UserId     string        `json:"userId"`
	Plan       planenum.Plan `json:"plan"`
	Everything bool          `json:"everything"`
	EndsAt     *time.Time    `json:"endsAt" extensions:"x-nullable"`
}

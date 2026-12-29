package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
)

// UserPlan is the plan a user was given last. Credits refill every period counted from StartsAt; after EndsAt the user
// is back on Free.
type UserPlan struct {
	BaseModel
	UserId   string
	Plan     planenum.Plan
	StartsAt time.Time
	EndsAt   time.Time
	GivenBy  *string // the admin who gave it
}

// PlanUse is one credit spent: CreatedAt says in which period. ItemId is what it was spent on (a job, or a use's own
// id), so the same job isn't charged twice.
type PlanUse struct {
	BaseModel
	UserId  string
	Feature featureenum.Feature
	ItemId  string
	Tries   int
	Extra   bool // a credit from a pack, spent after the plan's own
}

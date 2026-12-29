package plan

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// NoLimit is the limit of a feature a plan gives without counting.
const NoLimit = -1

// Access is what a user may do now: their plan's limits and the period their credits count in.
type Access struct {
	Plan       planenum.Plan
	Everything bool // an admin without a plan of their own
	EndsAt     *time.Time
	Since      time.Time // credits spent before this don't count
	RefillsAt  time.Time
	PaidSince  *time.Time // when the paid plan started: credits of packs bought since then count
	limits     map[featureenum.Feature][]int
}

// open features have no limit for an admin's own account. The rest keep Pro+'s numbers: they cost money by themselves
// (AI reviews of every match) or size things (resumes, searches).
var open = map[featureenum.Feature]bool{
	featureenum.JOB_VIEWS: true, featureenum.MATCH_VIEWS: true, featureenum.TAILORING: true, featureenum.MESSAGES: true,
	featureenum.REFERRALS: true, featureenum.JOB_CHECKS: true, featureenum.REWORDING: true, featureenum.FOLLOWS: true,
}

func limitOf(limits map[featureenum.Feature][]int, f featureenum.Feature, p planenum.Plan) int {
	if list := limits[f]; p.Index() < len(list) {
		return list[p.Index()]
	}

	return 0
}

// Limit is how many the plan gives: NoLimit, 0 when it isn't in the plan.
func (a Access) Limit(f featureenum.Feature) int {
	if a.Everything && open[f] {
		return NoLimit
	}

	return limitOf(a.limits, f, a.Plan)
}

// Has says whether the feature is in the plan at all.
func (a Access) Has(f featureenum.Feature) bool { return a.Limit(f) != 0 }

// All says whether the feature has no limit.
func (a Access) All(f featureenum.Feature) bool { return a.Limit(f) == NoLimit }

// more reports whether limit b gives more than a.
func more(b, a int) bool { return a != NoLimit && (b == NoLimit || b > a) }

// Next is the smallest plan that gives more of the feature, "" when none does.
func (a Access) Next(f featureenum.Feature) (planenum.Plan, int) {
	now := a.Limit(f)
	for _, p := range planenum.Ordered[a.Plan.Index():] {
		if l := limitOf(a.limits, f, p); more(l, now) {
			return p, l
		}
	}

	return "", 0
}

// accessOf works out a user's access at a moment.
func (s Settings) accessOf(st repository.PlanStanding, now time.Time) Access {
	now = now.In(s.Location)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, s.Location)
	a := Access{Plan: planenum.FREE, Since: month, RefillsAt: month.AddDate(0, 1, 0), limits: s.Limits}

	switch {
	case st.Plan != nil && now.Before(*st.EndsAt):
		a.Plan, a.EndsAt = *st.Plan, st.EndsAt
		if a.Plan != planenum.FREE { // a paid plan refills from the day it started, not with the month
			periods := max(0, now.Sub(*st.StartsAt)/s.Period)
			a.Since = st.StartsAt.Add(periods * s.Period)
			a.RefillsAt = a.Since.Add(s.Period)
			a.PaidSince = st.StartsAt
		}
	case st.Role == roleenum.ADMIN:
		a.Plan, a.Everything = planenum.PRO_PLUS, true
	case st.Plan != nil && st.EndsAt.After(month): // what the ended plan used doesn't count against Free
		a.Since = *st.EndsAt
	}

	return a
}

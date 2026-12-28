package planenum

import "slices"

type Plan string

const (
	FREE     Plan = "FREE"
	PRO      Plan = "PRO"
	PRO_PLUS Plan = "PRO_PLUS"
)

var PlanEnumMap = map[string]Plan{
	"FREE":     FREE,
	"PRO":      PRO,
	"PRO_PLUS": PRO_PLUS,
}

// Ordered is every plan, smallest first: the order of the values in each PLAN_* setting.
var Ordered = []Plan{FREE, PRO, PRO_PLUS}

// Index is the plan's place in Ordered (an unknown plan is the smallest).
func (p Plan) Index() int { return max(0, slices.Index(Ordered, p)) }

// Label is the plan's name as people see it.
func (p Plan) Label() string {
	switch p {
	case PRO:
		return "Pro"
	case PRO_PLUS:
		return "Pro+"
	default:
		return "Free"
	}
}

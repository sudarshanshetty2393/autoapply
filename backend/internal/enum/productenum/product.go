// Package productenum is what can be bought, and what buying it does.
package productenum

type Product string

const (
	PRO      Product = "PRO"
	PRO_PLUS Product = "PRO_PLUS"
	PACK     Product = "PACK" // extra credits on top of a paid plan
)

// Label is the product's name as people see it.
func (p Product) Label() string {
	switch p {
	case PRO:
		return "Pro"
	case PRO_PLUS:
		return "Pro+"
	default:
		return "Credit pack"
	}
}

// Kind is what a purchase does to the plan the user has.
type Kind string

const (
	NEW     Kind = "NEW"     // starts a plan
	RENEW   Kind = "RENEW"   // adds days to the end of the same plan
	UPGRADE Kind = "UPGRADE" // Pro becomes Pro+ for the days left
	CREDITS Kind = "CREDITS" // adds credits
)

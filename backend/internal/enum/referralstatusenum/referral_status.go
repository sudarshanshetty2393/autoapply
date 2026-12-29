// Package referralstatusenum is how far a user is with asking one person for a referral. They say so themselves.
package referralstatusenum

type ReferralStatus string

const (
	NOT_ASKED ReferralStatus = "NOT_ASKED"
	ASKED     ReferralStatus = "ASKED"
	REPLIED   ReferralStatus = "REPLIED"
	WRONG     ReferralStatus = "WRONG" // not the right person: hidden, the next one takes their place
)

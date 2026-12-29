package entity

import "time"

// Coupon takes a percentage off a price for a number of payments. How many it was used for is counted from the payments.
type Coupon struct {
	ID         string
	Code       string // capital letters and digits
	PercentOff int
	MaxUses    int
	Active     bool
	CreatedBy  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

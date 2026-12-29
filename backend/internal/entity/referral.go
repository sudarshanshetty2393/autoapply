package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/referralstatusenum"
)

// ReferralPerson is someone a user could ask, and how far they are with it.
type ReferralPerson struct {
	Id       string                            `json:"id"`
	URL      string                            `json:"url"`
	Name     string                            `json:"name"`
	Role     string                            `json:"role"`
	Kind     string                            `json:"kind"`
	Status   referralstatusenum.ReferralStatus `json:"status"`
	StatusAt *time.Time                        `json:"statusAt,omitempty"`
}

// ReferralPeople is a list of people in one column.
type ReferralPeople struct {
	List []ReferralPerson `json:"list"`
}

// ReferralAsk is a user's request for a referral for one job: whom to ask and the two texts, without a greeting.
type ReferralAsk struct {
	ID        string
	UserId    string
	JobId     string
	Message   string
	Note      string
	People    JSON[ReferralPeople] `gorm:"type:jsonb"`
	Rewrites  int                  // times the AI wrote the texts again
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PeopleSearch is what a web search for people at a company found, reused for every user for some days.
type PeopleSearch struct {
	CompanyId  string
	Kind       string               // the kind of work searched for
	People     JSON[ReferralPeople] `gorm:"type:jsonb"`
	SearchedAt time.Time
}

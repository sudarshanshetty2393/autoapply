package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
)

type Invite struct {
	BaseModel
	Email      string
	Role       roleenum.Role
	Status     invitestatusenum.InviteStatus
	InvitedBy  *string
	AcceptedAt *time.Time
	RevokedAt  *time.Time
	RevokedBy  *string
}

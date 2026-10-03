package admin

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
)

type CreateInviteRequest struct {
	Email string        `json:"email" validate:"required,email"`
	Role  roleenum.Role `json:"role" validate:"required,oneof=ADMIN USER"`
}

type ListInvitesRequest struct {
	Status string `form:"status" validate:"omitempty,oneof=PENDING ACCEPTED REVOKED"`
}

type UpdateUserRoleRequest struct {
	Role roleenum.Role `json:"role" validate:"required,oneof=ADMIN USER"`
}

type UpdateUserStatusRequest struct {
	Status userstatusenum.UserStatus `json:"status" validate:"required,oneof=ACTIVE DISABLED"`
}

type InviteResponse struct {
	Id         string                        `json:"id"`
	Email      string                        `json:"email"`
	Role       roleenum.Role                 `json:"role"`
	Status     invitestatusenum.InviteStatus `json:"status"`
	InvitedBy  *string                       `json:"invitedBy" extensions:"x-nullable"`
	AcceptedAt *time.Time                    `json:"acceptedAt" extensions:"x-nullable"`
	RevokedAt  *time.Time                    `json:"revokedAt" extensions:"x-nullable"`
	RevokedBy  *string                       `json:"revokedBy" extensions:"x-nullable"`
	CreatedAt  time.Time                     `json:"createdAt"`
}

type UserResponse struct {
	Id          string                    `json:"id"`
	Email       string                    `json:"email"`
	Name        *string                   `json:"name" extensions:"x-nullable"`
	Role        roleenum.Role             `json:"role"`
	Status      userstatusenum.UserStatus `json:"status"`
	LastLoginAt *time.Time                `json:"lastLoginAt" extensions:"x-nullable"`
	CreatedAt   time.Time                 `json:"createdAt"`
}

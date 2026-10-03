package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
)

type User struct {
	BaseModel
	Email       string
	Name        *string
	AvatarURL   *string
	GoogleSub   *string
	Role        roleenum.Role
	Status      userstatusenum.UserStatus
	LastLoginAt *time.Time
}

package userstatusenum

type UserStatus string

const (
	ACTIVE   UserStatus = "ACTIVE"
	DISABLED UserStatus = "DISABLED"
)

var UserStatusEnumMap = map[string]UserStatus{
	"ACTIVE":   ACTIVE,
	"DISABLED": DISABLED,
}

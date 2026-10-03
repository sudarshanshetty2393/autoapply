package invitestatusenum

type InviteStatus string

const (
	PENDING  InviteStatus = "PENDING"
	ACCEPTED InviteStatus = "ACCEPTED"
	REVOKED  InviteStatus = "REVOKED"
)

var InviteStatusEnumMap = map[string]InviteStatus{
	"PENDING":  PENDING,
	"ACCEPTED": ACCEPTED,
	"REVOKED":  REVOKED,
}

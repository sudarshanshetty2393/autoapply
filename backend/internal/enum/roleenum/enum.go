package roleenum

type Role string

const (
	ADMIN Role = "ADMIN"
	USER  Role = "USER"
)

var RoleEnumMap = map[string]Role{
	"ADMIN": ADMIN,
	"USER":  USER,
}

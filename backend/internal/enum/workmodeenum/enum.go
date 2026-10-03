package workmodeenum

type WorkMode string

const (
	ONSITE WorkMode = "ONSITE"
	HYBRID WorkMode = "HYBRID"
	REMOTE WorkMode = "REMOTE"
)

var WorkModeEnumMap = map[string]WorkMode{
	"ONSITE": ONSITE,
	"HYBRID": HYBRID,
	"REMOTE": REMOTE,
}

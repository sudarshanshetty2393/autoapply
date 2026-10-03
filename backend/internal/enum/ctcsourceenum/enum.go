package ctcsourceenum

type CtcSource string

const (
	LISTED  CtcSource = "LISTED"
	BAND    CtcSource = "BAND"
	UNKNOWN CtcSource = "UNKNOWN"
)

var CtcSourceEnumMap = map[string]CtcSource{
	"LISTED":  LISTED,
	"BAND":    BAND,
	"UNKNOWN": UNKNOWN,
}

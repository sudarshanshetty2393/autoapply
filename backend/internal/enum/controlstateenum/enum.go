package controlstateenum

type ControlState string

const (
	RUNNING ControlState = "RUNNING"
	PAUSED  ControlState = "PAUSED"
	STOPPED ControlState = "STOPPED"
)

var ControlStateEnumMap = map[string]ControlState{
	"RUNNING": RUNNING,
	"PAUSED":  PAUSED,
	"STOPPED": STOPPED,
}

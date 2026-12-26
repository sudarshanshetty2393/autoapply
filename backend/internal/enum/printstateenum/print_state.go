// Package printstateenum is where a written resume's PDF is.
package printstateenum

type PrintState string

const (
	NONE     PrintState = "NONE"
	PRINTING PrintState = "PRINTING"
	READY    PrintState = "READY"
	FAILED   PrintState = "FAILED"
)

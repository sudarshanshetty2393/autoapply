// Package tailorstateenum is where a match's tailored resume stands.
package tailorstateenum

type TailorState string

const (
	PROPOSED TailorState = "PROPOSED" // made for the user to review; never used unless they approve with it
	PRINTING TailorState = "PRINTING" // approved with it; the worker is printing the PDF (the match waits)
	READY    TailorState = "READY"    // printed: every application for this match sends it
	FAILED   TailorState = "FAILED"   // printing failed; the match went back to review
)

var TailorStateEnumMap = map[string]TailorState{
	"PROPOSED": PROPOSED,
	"PRINTING": PRINTING,
	"READY":    READY,
	"FAILED":   FAILED,
}

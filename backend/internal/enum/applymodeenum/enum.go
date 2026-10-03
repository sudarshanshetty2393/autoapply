package applymodeenum

type ApplyMode string

const (
	FULL_AUTO        ApplyMode = "FULL_AUTO"
	REVIEW_FIRST     ApplyMode = "REVIEW_FIRST"
	AUTO_ABOVE_SCORE ApplyMode = "AUTO_ABOVE_SCORE"
)

var ApplyModeEnumMap = map[string]ApplyMode{
	"FULL_AUTO":        FULL_AUTO,
	"REVIEW_FIRST":     REVIEW_FIRST,
	"AUTO_ABOVE_SCORE": AUTO_ABOVE_SCORE,
}

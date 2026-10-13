package skipstageenum

type SkipStage string

const (
	DEDUP      SkipStage = "DEDUP"
	FRESHNESS  SkipStage = "FRESHNESS"
	TITLE      SkipStage = "TITLE"
	LOCATION   SkipStage = "LOCATION"
	EXPERIENCE SkipStage = "EXPERIENCE"
	COMPANY    SkipStage = "COMPANY"
	CTC        SkipStage = "CTC"
	CATEGORY   SkipStage = "CATEGORY"
	SKILLS     SkipStage = "SKILLS"
	SCORE      SkipStage = "SCORE"
)

var SkipStageEnumMap = map[string]SkipStage{
	"DEDUP":      DEDUP,
	"FRESHNESS":  FRESHNESS,
	"TITLE":      TITLE,
	"LOCATION":   LOCATION,
	"EXPERIENCE": EXPERIENCE,
	"COMPANY":    COMPANY,
	"CTC":        CTC,
	"CATEGORY":   CATEGORY,
	"SKILLS":     SKILLS,
	"SCORE":      SCORE,
}

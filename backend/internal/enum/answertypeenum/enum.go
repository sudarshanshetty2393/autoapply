package answertypeenum

type AnswerType string

const (
	TEXT   AnswerType = "TEXT"
	YES_NO AnswerType = "YES_NO"
	CHOICE AnswerType = "CHOICE"
)

var AnswerTypeEnumMap = map[string]AnswerType{
	"TEXT":   TEXT,
	"YES_NO": YES_NO,
	"CHOICE": CHOICE,
}

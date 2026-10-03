package questionstatusenum

// QuestionStatus tracks an Unanswered inbox question.
type QuestionStatus string

const (
	OPEN     QuestionStatus = "OPEN"
	ANSWERED QuestionStatus = "ANSWERED"
)

var QuestionStatusEnumMap = map[string]QuestionStatus{
	"OPEN":     OPEN,
	"ANSWERED": ANSWERED,
}

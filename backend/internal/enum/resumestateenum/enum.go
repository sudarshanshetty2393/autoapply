package resumestateenum

// ResumeState is DRAFT until the first confirm, then CONFIRMED for the life of the resume.
type ResumeState string

const (
	DRAFT     ResumeState = "DRAFT"
	CONFIRMED ResumeState = "CONFIRMED"
)

var ResumeStateEnumMap = map[string]ResumeState{
	"DRAFT":     DRAFT,
	"CONFIRMED": CONFIRMED,
}

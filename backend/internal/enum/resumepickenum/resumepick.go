package resumepickenum

// ResumePick is who chose a match's resume: the score, the AI on a close call, or the user.
type ResumePick string

const (
	SCORE ResumePick = "SCORE"
	AI    ResumePick = "AI"
	USER  ResumePick = "USER"
)

var ResumePickEnumMap = map[string]ResumePick{
	"SCORE": SCORE,
	"AI":    AI,
	"USER":  USER,
}

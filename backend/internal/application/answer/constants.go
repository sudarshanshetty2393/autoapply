package answer

import "github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"

const (
	MsgAnswerNotFound = "answer not found"
	MaxVariants       = 20
	MaxVariantKeyLen  = 40
	MaxOptions        = 30
	AnswerYes         = "Yes"
	AnswerNo          = "No"
)

type defaultAnswer struct {
	Key      string
	Question string
	Type     answertypeenum.AnswerType
}

// DefaultAnswers are created (with empty values) the first time a user reads the answer bank.
var DefaultAnswers = []defaultAnswer{
	{Key: "about_me", Question: "Tell us about yourself", Type: answertypeenum.TEXT},
	{Key: "why_join", Question: "Why do you want to join us?", Type: answertypeenum.TEXT},
	{Key: "biggest_achievement", Question: "What is your biggest achievement?", Type: answertypeenum.TEXT},
	{Key: "cover_letter", Question: "Cover letter", Type: answertypeenum.TEXT},
	{Key: "is_18_plus", Question: "Are you 18 years or older?", Type: answertypeenum.YES_NO},
	{Key: "comfortable_hybrid", Question: "Are you comfortable with a hybrid work model?", Type: answertypeenum.YES_NO},
	{Key: "applied_before", Question: "Have you applied here before?", Type: answertypeenum.YES_NO},
	{Key: "willing_to_relocate", Question: "Are you willing to relocate?", Type: answertypeenum.YES_NO},
}

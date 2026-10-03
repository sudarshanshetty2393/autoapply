package entity

import (
	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
)

// Answer is one reusable form answer; Variants holds a different text per role tag.
type Answer struct {
	BaseModel
	UserId   string
	Key      string
	Question string
	Type     answertypeenum.AnswerType
	Options  pq.StringArray `gorm:"type:text[]"`
	Value    string
	Variants StringMap `gorm:"type:jsonb"`
}

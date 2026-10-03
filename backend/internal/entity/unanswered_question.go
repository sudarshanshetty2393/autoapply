package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
)

// UnansweredQuestion is a required form question the bot could not answer. Once the
// user answers it, the answer goes to the answer bank and is reused everywhere.
type UnansweredQuestion struct {
	BaseModel
	UserId          string
	QuestionKey     string
	Label           string
	FieldKind       string
	Options         pq.StringArray `gorm:"type:text[]"`
	Status          questionstatusenum.QuestionStatus
	AnswerKey       *string
	Occurrences     int
	LastJobId       *string
	LastCompanyName *string
	AnsweredAt      *time.Time
}

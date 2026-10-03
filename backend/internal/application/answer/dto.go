package answer

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
)

type SaveAnswerRequest struct {
	Key      string                    `json:"key" validate:"required,min=2,max=50"`
	Question string                    `json:"question" validate:"required,max=500"`
	Type     answertypeenum.AnswerType `json:"type" validate:"required,oneof=TEXT YES_NO CHOICE"`
	Options  []string                  `json:"options,omitempty" validate:"omitempty,dive,min=1,max=100"`
	Value    string                    `json:"value,omitempty"`
	Variants map[string]string         `json:"variants,omitempty"`
}

type AnswerResponse struct {
	Key       string                    `json:"key"`
	Question  string                    `json:"question"`
	Type      answertypeenum.AnswerType `json:"type"`
	Options   []string                  `json:"options"`
	Value     string                    `json:"value"`
	Variants  map[string]string         `json:"variants"`
	UpdatedAt time.Time                 `json:"updatedAt"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

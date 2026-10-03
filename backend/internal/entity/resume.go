package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
)

// Resume is one of the user's resume slots. CurrentVersionId is the confirmed file in use;
// DraftVersionId is an uploaded file waiting for confirmation.
type Resume struct {
	BaseModel
	UserId            string
	Name              string
	RoleTags          pq.StringArray `gorm:"type:text[]"`
	Skills            pq.StringArray `gorm:"type:text[]"`
	IsDefault         bool
	IsActive          bool
	State             resumestateenum.ResumeState
	CurrentVersionId  *string
	DraftVersionId    *string
	ConfirmedAt       *time.Time
	LockedUntil       *time.Time
	SkillsConfirmedAt *time.Time
}

// IsLocked reports whether the resume is inside its post-confirm lock window.
func (r Resume) IsLocked(now time.Time) bool {
	return r.LockedUntil != nil && now.Before(*r.LockedUntil)
}

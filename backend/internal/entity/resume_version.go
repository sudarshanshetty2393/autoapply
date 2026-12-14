package entity

import (
	"time"

	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// ResumeVersion is one uploaded file. StorageKey is where the PDF lives in object storage.
type ResumeVersion struct {
	BaseModel
	ResumeId         string
	UserId           string
	VersionNo        int
	StorageKey       string
	FileName         string
	ContentType      string
	SizeBytes        int64
	Sha256           string
	Status           versionstatusenum.VersionStatus
	ExtractionStatus extractionstatusenum.ExtractionStatus
	ExtractedText    *string
	SuggestedSkills  pq.StringArray `gorm:"type:text[]"`
	ExtractionError  *string
	ExtractedAt      *time.Time
	ConfirmedAt      *time.Time
	Embedding        *pgvector.Vector `gorm:"type:vector"`

	// the AI's reading of the whole resume (FocusAt nil: not read yet); the user may correct role and stack
	FocusRole    *string
	FocusStack   pq.StringArray `gorm:"type:text[]"`
	FocusDomains pq.StringArray `gorm:"type:text[]"`
	FocusSummary *string
	// full-time experience in years and the year the latest degree ends, as the AI read them (nil: not read)
	FocusExperienceYears *float64
	FocusGraduationYear  *int
	FocusAt              *time.Time

	// the resume split into sections with its spelling mistakes (nil: not read yet), and its latest ATS check
	Structured JSON[ResumeStructured] `gorm:"type:jsonb"`
	Ats        JSON[ats.Report]       `gorm:"type:jsonb"`
	AtsScore   *int
	// AtsAttempts counts failed AI readings of the sections; the catch-up gives up after a few
	AtsAttempts int
	FocusEdited bool
}

// ResumeStructured is the AI's reading of a resume into sections, kept with its version.
type ResumeStructured struct {
	Doc   resumedoc.Doc `json:"doc"`
	Typos []ats.Typo    `json:"typos"`
}

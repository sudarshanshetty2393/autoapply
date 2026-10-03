package entity

import (
	"time"

	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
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
}

package resume

import (
	"context"
	"io"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings are the resume rules from config (RESUME_*).
type Settings struct {
	MaxResumes         int
	MaxFileSizeBytes   int64
	LockDuration       time.Duration
	MaxNameLength      int
	MaxRoleTags        int
	MaxSkills          int
	ExtractMaxAttempts int
	Location           *time.Location
}

// Embedder turns resume text into a vector for similarity scoring (optional).
type Embedder interface {
	CanEmbed() bool
	Embed(ctx context.Context, text string) ([]float32, error)
}

// ChangeListener hears that a user's usable resumes changed, so matching reruns.
type ChangeListener interface {
	ResumeChanged(ctx context.Context, userId string) httperror.AppError
}

// FileUpload is a PDF received by the controller.
type FileUpload struct {
	FileName string
	Data     []byte
}

type UploadResumeRequest struct {
	Name     string
	RoleTags []string
	File     FileUpload
}

type UpdateResumeRequest struct {
	Name      *string   `json:"name"`
	RoleTags  *[]string `json:"roleTags"`
	IsActive  *bool     `json:"isActive"`
	IsDefault *bool     `json:"isDefault"`
}

type ConfirmSkillsRequest struct {
	Skills []string `json:"skills" validate:"required,min=1"`
}

type VersionResponse struct {
	Id               string                                `json:"id"`
	VersionNo        int                                   `json:"versionNo"`
	FileName         string                                `json:"fileName"`
	SizeBytes        int64                                 `json:"sizeBytes"`
	Sha256           string                                `json:"sha256"`
	Status           versionstatusenum.VersionStatus       `json:"status"`
	ExtractionStatus extractionstatusenum.ExtractionStatus `json:"extractionStatus"`
	SuggestedSkills  []string                              `json:"suggestedSkills"`
	ExtractionError  *string                               `json:"extractionError"`
	ExtractedAt      *time.Time                            `json:"extractedAt"`
	ConfirmedAt      *time.Time                            `json:"confirmedAt"`
	CreatedAt        time.Time                             `json:"createdAt"`
	ViewURL          string                                `json:"viewUrl"`
}

type ResumeResponse struct {
	Id                string                      `json:"id"`
	Name              string                      `json:"name"`
	RoleTags          []string                    `json:"roleTags"`
	Skills            []string                    `json:"skills"`
	IsDefault         bool                        `json:"isDefault"`
	IsActive          bool                        `json:"isActive"`
	State             resumestateenum.ResumeState `json:"state"`
	LockState         string                      `json:"lockState"`
	ConfirmedAt       *time.Time                  `json:"confirmedAt"`
	LockedUntil       *time.Time                  `json:"lockedUntil"`
	SkillsConfirmedAt *time.Time                  `json:"skillsConfirmedAt"`
	CurrentVersion    *VersionResponse            `json:"currentVersion"`
	DraftVersion      *VersionResponse            `json:"draftVersion"`
	ViewURL           string                      `json:"viewUrl"`
	CreatedAt         time.Time                   `json:"createdAt"`
}

type ResumeDetailResponse struct {
	ResumeResponse
	Versions []VersionResponse `json:"versions"`
}

type ResumeListResponse struct {
	Resumes []ResumeResponse `json:"resumes"`
	Used    int              `json:"used"`
	Limit   int              `json:"limit"`
}

// FileResult is a PDF opened for streaming; the caller must close Body.
type FileResult struct {
	Body        io.ReadCloser
	SizeBytes   int64
	FileName    string
	ContentType string
}

type MessageResponse struct {
	Message string `json:"message"`
}

package resume

import (
	"context"
	"io"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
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
	DescribeBatch      int
	Location           *time.Location
	Ats                AtsSettings
	Builder            BuilderSettings
}

// BuilderSettings limits the resume builder's AI use.
type BuilderSettings struct {
	RewritesPerDay int
	MaxBodyBytes   int64 // a preview or save request larger than this is refused
}

// PDFPrinter prints a built resume's HTML to PDF (the worker's Chrome).
type PDFPrinter interface {
	PDF(ctx context.Context, html []byte) ([]byte, error)
}

// BuilderDocRequest is the resume as edited in the builder, with the template to print it with.
type BuilderDocRequest struct {
	// BaseVersionId is the version the builder started from; a save is refused once another version is in use
	BaseVersionId string        `json:"baseVersionId"`
	Doc           resumedoc.Doc `json:"doc"`
	Template      string        `json:"template" validate:"required,oneof=CLASSIC MODERN"`
}

// BuilderResponse is the builder's starting point: the resume (as written, or reworded by the AI), what the fact
// check turned down, the contact line from the profile, and the AI rewrites left today.
type BuilderResponse struct {
	BaseVersionId string              `json:"baseVersionId"`
	Doc           resumedoc.Doc       `json:"doc"`
	Removed       []resumedoc.Removed `json:"removed"`
	Contact       resumedoc.Contact   `json:"contact"`
	Templates     []string            `json:"templates"`
	RewritesLeft  int                 `json:"rewritesLeft"`
}

// BuilderPreviewResponse is the live check of the edited resume and the page as it will print.
type BuilderPreviewResponse struct {
	Report ats.Report `json:"report"`
	HTML   string     `json:"html"`
}

// AtsSettings tunes where the ATS check's keywords come from.
type AtsSettings struct {
	DemandDays     int
	MinMatches     int
	CategorySample int
	Keywords       int
	MinSkillShare  float64
	MaxTries       int
	RecheckAfter   time.Duration
	Scale          ats.Scale
}

// ResumeAI turns resume text into a vector for similarity scoring and reads what the resume is aimed at
// (both optional: without a provider the resume is still usable).
type ResumeAI interface {
	CanEmbed() bool
	Embed(ctx context.Context, text string) ([]float32, error)
	HasLLM() bool
	DescribeResume(ctx context.Context, text string) (llm.ResumeFocus, error)
	StructureResume(ctx context.Context, text string) (llm.ResumeReading, error)
	RewriteResume(ctx context.Context, doc resumedoc.Doc, wanted []string) (resumedoc.Rewrite, string, error)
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
	Name      *string   `json:"name,omitempty" extensions:"x-nullable"`
	RoleTags  *[]string `json:"roleTags,omitempty" extensions:"x-nullable"`
	IsActive  *bool     `json:"isActive,omitempty" extensions:"x-nullable"`
	IsDefault *bool     `json:"isDefault,omitempty" extensions:"x-nullable"`
}

// UpdateFocusRequest corrects the AI's reading of a resume: the role it targets and its main stack.
type UpdateFocusRequest struct {
	Role      string   `json:"role" validate:"required,min=2,max=80"`
	MainStack []string `json:"mainStack" validate:"required,min=1,max=10,dive,min=1,max=40"`
}

// FocusResponse is what the AI read the resume as (Edited: the user corrected it).
type FocusResponse struct {
	Role      string     `json:"role"`
	MainStack []string   `json:"mainStack"`
	Domains   []string   `json:"domains"`
	Summary   string     `json:"summary"`
	Edited    bool       `json:"edited"`
	ReadAt    *time.Time `json:"readAt" extensions:"x-nullable"`
	// full-time experience read from the resume (pre-fills the search's experience band) and graduation year
	ExperienceYears *float64 `json:"experienceYears" extensions:"x-nullable"`
	GraduationYear  *int     `json:"graduationYear" extensions:"x-nullable"`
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
	ExtractionError  *string                               `json:"extractionError" extensions:"x-nullable"`
	ExtractedAt      *time.Time                            `json:"extractedAt" extensions:"x-nullable"`
	ConfirmedAt      *time.Time                            `json:"confirmedAt" extensions:"x-nullable"`
	CreatedAt        time.Time                             `json:"createdAt"`
	ViewURL          string                                `json:"viewUrl"`
	Focus            *FocusResponse                        `json:"focus" extensions:"x-nullable"`
	// Ats is the latest ATS readiness check (nil until the resume has been read)
	Ats *ats.Report `json:"ats" extensions:"x-nullable"`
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
	ConfirmedAt       *time.Time                  `json:"confirmedAt" extensions:"x-nullable"`
	LockedUntil       *time.Time                  `json:"lockedUntil" extensions:"x-nullable"`
	SkillsConfirmedAt *time.Time                  `json:"skillsConfirmedAt" extensions:"x-nullable"`
	CurrentVersion    *VersionResponse            `json:"currentVersion" extensions:"x-nullable"`
	DraftVersion      *VersionResponse            `json:"draftVersion" extensions:"x-nullable"`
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

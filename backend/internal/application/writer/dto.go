package writer

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/printstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumetex"
)

// Settings come from WRITER_* env settings (and the ATS scale from RESUME_*).
type Settings struct {
	MaxDocs          int
	MaxSourceBytes   int
	MaxTargetChars   int
	MaxNameLength    int
	DemandFor        time.Duration
	PrintMaxAttempts int
	Scale            ats.Scale
}

// Card is one written resume in the list.
type Card struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Template  string    `json:"template"`
	Score     *int      `json:"score" extensions:"x-nullable"` // ATS score at the last save, as shown
	ResumeId  *string   `json:"resumeId" extensions:"x-nullable"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ListResponse struct {
	Resumes []Card `json:"resumes"`
	Max     int    `json:"max"`
}

type CreateRequest struct {
	Name     string `json:"name" validate:"required"`
	Start    string `json:"start" validate:"required,oneof=BLANK RESUME PASTE"`
	ResumeId string `json:"resumeId" validate:"required_if=Start RESUME,max=32"`
	Source   string `json:"source"`
}

// DetailResponse is a written resume to edit.
type DetailResponse struct {
	Card
	Source       string `json:"source"`
	Target       string `json:"target"`
	Revision     int    `json:"revision"`
	RewritesLeft int    `json:"rewritesLeft"`
	// the PDF: READY and PrintRevision == Revision when it shows this text
	PrintState    printstateenum.PrintState `json:"printState" enums:"NONE,PRINTING,READY,FAILED"`
	PrintRevision int                       `json:"printRevision"`
}

// SaveRequest is the resume as source, or, from the form, as fields (then Source is ignored).
type SaveRequest struct {
	Name     string             `json:"name" validate:"required"`
	Source   string             `json:"source"`
	Doc      *resumedoc.Doc     `json:"doc" extensions:"x-nullable"`
	Contact  *resumedoc.Contact `json:"contact" extensions:"x-nullable"`
	Template string             `json:"template" validate:"required,oneof=LATEX CLASSIC MODERN"`
	Target   string             `json:"target"`
	Revision int                `json:"revision" validate:"required,gte=1"`
	// Editor names the open editor and Save counts its saves, so a save whose answer got lost can be sent again
	Editor string `json:"editor" validate:"max=32"`
	Save   int    `json:"save" validate:"gte=0"`
}

type SaveResponse struct {
	Revision  int       `json:"revision"`
	Score     int       `json:"score"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// PreviewRequest is the resume being edited: as source, or, from the form, as fields (then Source is ignored).
type PreviewRequest struct {
	Source   string             `json:"source"`
	Doc      *resumedoc.Doc     `json:"doc" extensions:"x-nullable"`
	Contact  *resumedoc.Contact `json:"contact" extensions:"x-nullable"`
	Template string             `json:"template" validate:"required,oneof=LATEX CLASSIC MODERN"`
	Target   string             `json:"target"`
}

// PreviewResponse is the same resume both ways, how it prints, its ATS report and what in the source needs a look.
type PreviewResponse struct {
	Source   string              `json:"source"`
	Doc      resumedoc.Doc       `json:"doc"`
	Contact  resumedoc.Contact   `json:"contact"`
	Problems []resumetex.Problem `json:"problems"`
	HTML     string              `json:"html"`
	Report   ats.Report          `json:"report"`
}

type RewordRequest struct {
	Source string `json:"source" validate:"required"`
	Target string `json:"target"`
}

type RewordResponse struct {
	Source       string              `json:"source"`
	Changed      int                 `json:"changed"`
	Removed      []resumedoc.Removed `json:"removed"`
	RewritesLeft int                 `json:"rewritesLeft"`
}

type UseResponse struct {
	ResumeId string `json:"resumeId"`
	Replaced bool   `json:"replaced"` // a new version of the resume made from this one before
}

package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/printstateenum"
)

// WrittenResume is a resume written in the resume writer. It stands on its own: jobs only get it once the user turns
// its PDF into one of their resumes (ResumeId).
type WrittenResume struct {
	ID       string
	UserId   string
	Name     string
	Source   string // LaTeX-style source (pkg/resumetex)
	Template string
	Target   string // the job description it is scored against ("": the user's own jobs)
	Score    *int   // the checker's own score at the last save
	// Revision counts saves; a save from an older one is refused
	Revision int
	// Editor is the open editor that saved last and EditorSave the number of that save: when its answer was lost on
	// the way, the same editor's next save isn't mistaken for one from another tab
	Editor     string
	EditorSave int
	ResumeId   *string

	PrintState    printstateenum.PrintState
	PrintRevision int // the revision the PDF shows
	PrintKey      *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

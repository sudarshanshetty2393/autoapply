package applier

import (
	"context"
	"time"

	"github.com/go-rod/rod"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// FieldKind is how a form control is filled.
type FieldKind string

const (
	KindText     FieldKind = "text"
	KindTextarea FieldKind = "textarea"
	KindSelect   FieldKind = "select"
	KindCombobox FieldKind = "combobox"
	KindRadio    FieldKind = "radio"
	KindCheckbox FieldKind = "checkbox"
	KindFile     FieldKind = "file"
)

// Well-known field keys set by handlers from the ATS's own field names.
const (
	KeyResume      = "resume"
	KeyCoverLetter = "cover_letter"
)

// Field is one question on an application form (a radio or checkbox group is one field).
type Field struct {
	Ref       string    `json:"ref"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	ElementId string    `json:"id"`
	Label     string    `json:"label"`
	Kind      FieldKind `json:"kind"`
	InputType string    `json:"inputType"`
	Required  bool      `json:"required"`
	Options   []string  `json:"options"`
}

// IsChoice is true when the answer must be one of the field's options.
func (f Field) IsChoice() bool {
	switch f.Kind {
	case KindSelect, KindRadio, KindCheckbox:
		return true
	case KindCombobox:
		return len(f.Options) > 0
	default:
		return false
	}
}

// Value is what to put in a field. Text is the typed text or the exact option text;
// Choices lists the options to tick in a checkbox group.
type Value struct {
	Text    string
	Choices []string
	Source  string
	// Alternates are more answers for a dropdown searched by typing, tried in order when Text finds no option.
	Alternates []string
}

// Resolution maps field refs to values; Missing are required fields without an answer.
type Resolution struct {
	Values  map[string]Value
	Missing []Field
}

// Resolver answers form fields from the user's profile, answer bank and skill years.
type Resolver interface {
	Resolve(ctx context.Context, fields []Field) Resolution
}

type ApplyInput struct {
	FormURL    string
	ResumePath string
	Resolver   Resolver
	// Submit is true only when every submit lock is open; handlers without submit support refuse it.
	Submit bool
}

// Outcome is how a form attempt ended.
type Outcome string

const (
	OutcomeFilled     Outcome = "FILLED" // dry run: everything filled, not submitted
	OutcomeSubmitted  Outcome = "SUBMITTED"
	OutcomeCaptcha    Outcome = "CAPTCHA"
	OutcomeLogin      Outcome = "LOGIN_REQUIRED"
	OutcomeNeedsInput Outcome = "NEEDS_INPUT"
	OutcomeClosed     Outcome = "CLOSED"
	// after Submit: the form showed errors, so nothing was sent
	OutcomeRefused Outcome = "REFUSED"
	// after Submit: the site sent a code to the candidate's email before it accepts the application
	OutcomeEmailCode Outcome = "EMAIL_CODE"
	// after Submit: no confirmation and no error within the wait; treated as sent and never retried
	OutcomeUnsure Outcome = "UNSURE"
)

type FilledField struct {
	Label    string
	Value    string
	Source   string
	Required bool
}

type ApplyResult struct {
	Outcome      Outcome
	Filled       []FilledField
	Missing      []Field
	Screenshot   []byte
	Notes        []string
	FinalURL     string
	Confirmation string
}

// Applier fills one ATS's application form (requirements "Core Go interfaces").
type Applier interface {
	ATS() atsenum.ATS
	CanApply(job entity.Job, company entity.Company) bool
	FormURL(job entity.Job, company entity.Company) string
	// SupportsSubmit is the third submit lock: false means the handler never clicks Submit.
	SupportsSubmit() bool
	Apply(ctx context.Context, page *rod.Page, in ApplyInput) (ApplyResult, error)
}

// Settings are timings and limits for driving forms (BROWSER_* env).
type Settings struct {
	PageTimeout       time.Duration
	ActionTimeout     time.Duration
	Settle            time.Duration
	OptionWait        time.Duration
	ScreenshotQuality int
	MaxOptions        int
	// SubmitWait is how long to watch the page after Submit for a confirmation or an error
	SubmitWait time.Duration
}

// Registry finds the handler for a job.
type Registry struct {
	appliers []Applier
}

func NewRegistry(settings Settings) *Registry {
	return &Registry{appliers: []Applier{NewGreenhouse(settings), NewLever(settings)}}
}

// NewRegistryWith builds a registry from the given handlers (tests use fakes).
func NewRegistryWith(appliers ...Applier) *Registry {
	return &Registry{appliers: appliers}
}

// HasHandler reports whether some handler fills forms on this job board.
func (r *Registry) HasHandler(ats atsenum.ATS) bool {
	for _, a := range r.appliers {
		if a.ATS() == ats {
			return true
		}
	}

	return false
}

// For returns the handler that can fill this job's form, or nil (apply by hand).
func (r *Registry) For(job entity.Job, company entity.Company) Applier {
	for _, a := range r.appliers {
		if a.CanApply(job, company) {
			return a
		}
	}

	return nil
}

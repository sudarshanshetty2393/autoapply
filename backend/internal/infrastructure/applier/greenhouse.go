package applier

import (
	"context"
	"fmt"
	"net/url"

	"github.com/go-rod/rod"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

const greenhouseFormURL = "https://job-boards.greenhouse.io/embed/job_app?for=%s&token=%s"

// greenhouseKeys maps Greenhouse's fixed field ids to profile keys.
var greenhouseKeys = map[string]string{
	"first_name":         "first_name",
	"last_name":          "last_name",
	"preferred_name":     "preferred_name",
	"email":              "email",
	"phone":              "phone_local", // the country is a separate dropdown
	"country":            "phone_country",
	"candidate-location": "city",
	"resume":             KeyResume,
	"cover_letter":       KeyCoverLetter,
	"gender":             "gender",
	"hispanic_ethnicity": "ethnicity",
	"race":               "ethnicity",
	"veteran_status":     "veteran",
	"disability_status":  "disability",
}

// Greenhouse fills the hosted Greenhouse form. Every board has the same embed URL, even
// when the company shows its jobs on its own site.
type Greenhouse struct {
	engine engine
}

func NewGreenhouse(settings Settings) *Greenhouse {
	return &Greenhouse{engine: engine{settings: settings}}
}

func (g *Greenhouse) ATS() atsenum.ATS { return atsenum.GREENHOUSE }

func (g *Greenhouse) SupportsSubmit() bool { return true }

func (g *Greenhouse) CanApply(job entity.Job, company entity.Company) bool {
	return job.ATS == atsenum.GREENHOUSE && company.BoardToken != nil && *company.BoardToken != "" && job.ExternalId != ""
}

func (g *Greenhouse) FormURL(job entity.Job, company entity.Company) string {
	return fmt.Sprintf(greenhouseFormURL, url.QueryEscape(*company.BoardToken), url.QueryEscape(job.ExternalId))
}

func (g *Greenhouse) Apply(ctx context.Context, page *rod.Page, in ApplyInput) (ApplyResult, error) {
	return g.engine.run(ctx, page, in, formSpec{
		root:   "#application-form",
		keyOf:  func(f Field) string { return greenhouseKeys[f.ElementId] },
		submit: `#application-form button[type="submit"], #application-form input[type="submit"]`,
	})
}

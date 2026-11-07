package applier

import (
	"context"
	"fmt"
	"net/url"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

const leverFormURL = "https://jobs.lever.co/%s/%s/apply"

// leverKeys maps Lever's fixed field names to profile keys.
var leverKeys = map[string]string{
	"name":            "full_name",
	"email":           "email",
	"phone":           "phone",
	"org":             "current_company",
	"location":        "city",
	"resume":          KeyResume,
	"urls[LinkedIn]":  "linkedin",
	"urls[GitHub]":    "github",
	"urls[Portfolio]": "portfolio",
	"urls[Other]":     "portfolio",
	"eeo[gender]":     "gender",
	"eeo[race]":       "ethnicity",
	"eeo[veteran]":    "veteran",
	"eeo[disability]": "disability",
}

// Lever fills jobs.lever.co application forms.
type Lever struct {
	engine engine
}

func NewLever(settings Settings) *Lever {
	return &Lever{engine: engine{settings: settings}}
}

func (l *Lever) ATS() atsenum.ATS { return atsenum.LEVER }

func (l *Lever) SupportsSubmit() bool { return true }

func (l *Lever) CanApply(job entity.Job, company entity.Company) bool {
	return job.ATS == atsenum.LEVER && company.BoardToken != nil && *company.BoardToken != "" && job.ExternalId != ""
}

func (l *Lever) FormURL(job entity.Job, company entity.Company) string {
	return fmt.Sprintf(leverFormURL, url.PathEscape(*company.BoardToken), url.PathEscape(job.ExternalId))
}

func (l *Lever) Apply(ctx context.Context, page *rod.Page, in ApplyInput) (ApplyResult, error) {
	return l.engine.run(ctx, page, in, formSpec{
		root:      "#application-form, form[action*=apply]",
		keyOf:     func(f Field) string { return leverKeys[f.Name] },
		afterFill: l.pickLocation,
		submit:    `#btn-submit, #application-form button[type="submit"], form[action*=apply] button[type="submit"]`,
	})
}

// pickLocation chooses the first suggestion after typing into Lever's location box.
func (l *Lever) pickLocation(ctx context.Context, page *rod.Page, f Field) {
	if f.Name != "location" {
		return
	}

	_ = sleep(ctx, l.engine.settings.OptionWait)

	if suggestion, err := l.engine.act(page).Sleeper(rod.NotFoundSleeper).Element(".dropdown-location"); err == nil {
		_ = suggestion.Click(proto.InputMouseButtonLeft, 1)
	}
}

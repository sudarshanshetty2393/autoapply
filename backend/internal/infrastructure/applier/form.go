package applier

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

var (
	//go:embed scan.js
	scanJS string
	//go:embed page.js
	pageJS string
	//go:embed submit.js
	submitJS string
)

const (
	maxShownOptions  = 3
	optionPolls      = 6
	captchaVisible   = "visible"
	captchaInvisible = "invisible"
	sourceResume     = "resume"

	NoteDryRun           = "dry run: form filled, not submitted"
	NoteInvisibleCaptcha = "the form has an invisible CAPTCHA that may challenge a real submit"
	NoteSubmitted        = "submitted: the site confirmed the application"
	NoteUnsure           = "submitted, but the site showed no confirmation; check your email before applying again"
	NoteRefused          = "not sent: the form showed errors"
	NoteEmailCode        = "not sent: the site wants a code from your email first"
	NoteChallenge        = "not sent: a CAPTCHA challenge appeared on Submit"

	submitPoll       = time.Second
	refusedPolls     = 3 // field errors must stay this many polls before the form counts as refused
	submitStartLimit = 10 * time.Second
)

// ErrSubmitNotSupported is returned if a handler without submit support is asked to submit.
var ErrSubmitNotSupported = errors.New("this form handler cannot submit applications")

// formSpec is what differs between ATS forms; the engine does the rest.
type formSpec struct {
	root      string
	keyOf     func(f Field) string
	afterFill func(ctx context.Context, page *rod.Page, f Field)
	// submit is the CSS selector of the form's Submit button ("" = the handler can't submit)
	submit string
}

// afterSubmit is what submit.js reads after the click.
type afterSubmit struct {
	Confirmed bool     `json:"confirmed"`
	Errors    []string `json:"errors"`
	Captcha   bool     `json:"captcha"`
	Code      bool     `json:"code"`
	FormGone  bool     `json:"formGone"`
	URL       string   `json:"url"`
}

type pageState struct {
	Captcha   string `json:"captcha"`
	Password  bool   `json:"password"`
	LoginText bool   `json:"loginText"`
	Closed    bool   `json:"closed"`
	HasForm   bool   `json:"hasForm"`
	URL       string `json:"url"`
}

type engine struct {
	settings Settings
}

// run opens the form, fills every answerable field and reports what blocks submitting. It clicks Submit only
// when in.Submit is set (every lock open) and the form is complete; after the click it never returns an error,
// so a submitted application is never retried.
func (e engine) run(ctx context.Context, page *rod.Page, in ApplyInput, spec formSpec) (ApplyResult, error) {
	result := ApplyResult{}

	if in.Submit && spec.submit == "" {
		return result, ErrSubmitNotSupported
	}

	state, err := e.open(ctx, page, in.FormURL, spec.root)
	if err != nil {
		return result, err
	}

	result.FinalURL = state.URL

	switch {
	case !state.HasForm && state.Closed:
		result.Outcome = OutcomeClosed
		return result, nil
	case state.Password || (!state.HasForm && state.LoginText):
		result.Outcome = OutcomeLogin
		result.Screenshot = e.screenshot(page)
		return result, nil
	case !state.HasForm && state.Captcha == captchaVisible:
		result.Outcome = OutcomeCaptcha
		result.Screenshot = e.screenshot(page)
		return result, nil
	case !state.HasForm:
		return result, errors.New("application form not found on the page")
	}

	if state.Captcha == captchaInvisible {
		result.Notes = append(result.Notes, NoteInvisibleCaptcha)
	}

	fields, err := e.fillForm(ctx, page, in, spec, &result)
	if err != nil {
		return result, err
	}

	result.Screenshot = e.screenshot(page)

	switch {
	case len(result.Missing) > 0:
		result.Outcome = OutcomeNeedsInput
	case state.Captcha == captchaVisible:
		result.Outcome = OutcomeCaptcha
	case in.Submit:
		e.submit(ctx, page, spec, fields, &result)
	default:
		result.Outcome = OutcomeFilled
		result.Notes = append(result.Notes, NoteDryRun)
	}

	return result, nil
}

// submit checks the form one last time, clicks Submit and reads what the site answers. Every way it can end is
// an outcome, never an error: once clicked, the application may have been sent.
func (e engine) submit(ctx context.Context, page *rod.Page, spec formSpec, fields []Field, result *ApplyResult) {
	// a required field that lost its value (some forms reset fields after reading the resume) stops the submit
	if empty := e.stillEmpty(page, fields, nil); len(empty) > 0 {
		result.Missing = append(result.Missing, empty...)
		result.Outcome = OutcomeNeedsInput
		return
	}

	button, err := e.act(page).Timeout(submitStartLimit).Element(spec.submit)
	if err != nil {
		result.Outcome = OutcomeRefused
		result.Notes = append(result.Notes, NoteRefused+": the Submit button was not found")
		return
	}
	_ = button.ScrollIntoView()

	if err := button.Click(proto.InputMouseButtonLeft, 1); err != nil {
		result.Outcome = OutcomeRefused
		result.Notes = append(result.Notes, NoteRefused+": the Submit button could not be clicked ("+err.Error()+")")
		return
	}

	e.readSubmit(ctx, page, spec, result)
	result.Screenshot = e.screenshot(page)
}

// readSubmit watches the page for SubmitWait: a confirmation wins at once; an email-code step or a CAPTCHA
// challenge stops at once; field errors count once they stay for a few polls. Nothing clear is "unsure".
func (e engine) readSubmit(ctx context.Context, page *rod.Page, spec formSpec, result *ApplyResult) {
	deadline := time.Now().Add(e.settings.SubmitWait)
	errorPolls := 0
	var last afterSubmit

	for time.Now().Before(deadline) {
		if sleep(ctx, submitPoll) != nil {
			break
		}

		var now afterSubmit
		// the page may be navigating: a failed read just waits for the next poll
		if evalJSON(e.act(page), &now, submitJS, spec.root) != nil {
			continue
		}
		last = now

		switch {
		case now.Confirmed:
			result.Outcome, result.FinalURL = OutcomeSubmitted, now.URL
			result.Confirmation = NoteSubmitted
			result.Notes = append(result.Notes, NoteSubmitted)
			return
		case now.Code:
			result.Outcome = OutcomeEmailCode
			result.Notes = append(result.Notes, NoteEmailCode)
			return
		case now.Captcha:
			result.Outcome = OutcomeCaptcha
			result.Notes = append(result.Notes, NoteChallenge)
			return
		case len(now.Errors) > 0 && !now.FormGone:
			errorPolls++
			if errorPolls >= refusedPolls {
				result.Outcome = OutcomeRefused
				result.Notes = append(result.Notes, NoteRefused+": "+strings.Join(now.Errors, "; "))
				return
			}
		default:
			errorPolls = 0
		}
	}

	result.Outcome = OutcomeUnsure
	result.Notes = append(result.Notes, NoteUnsure)
	if last.URL != "" {
		result.FinalURL = last.URL
	}
}

func (e engine) open(ctx context.Context, page *rod.Page, url string, root string) (pageState, error) {
	var state pageState

	loading := page.Timeout(e.settings.PageTimeout)
	if err := loading.Navigate(url); err != nil {
		return state, fmt.Errorf("opening %s: %w", url, err)
	}

	if err := loading.WaitLoad(); err != nil {
		return state, fmt.Errorf("loading %s: %w", url, err)
	}

	if err := sleep(ctx, e.settings.Settle); err != nil {
		return state, err
	}

	if err := evalJSON(e.act(page), &state, pageJS, root); err != nil {
		return state, fmt.Errorf("reading page: %w", err)
	}

	return state, nil
}

func (e engine) fillForm(ctx context.Context, page *rod.Page, in ApplyInput, spec formSpec, result *ApplyResult) ([]Field, error) {
	var fields []Field
	if err := evalJSON(e.act(page), &fields, scanJS, spec.root, e.settings.MaxOptions); err != nil {
		return nil, fmt.Errorf("reading form fields: %w", err)
	}

	for i := range fields {
		fields[i].Key = spec.keyOf(fields[i])
		if fields[i].Kind == KindCombobox {
			fields[i].Options = e.comboOptions(ctx, page, fields[i])
			// a list cut off at MaxOptions (thousands of schools) is searched by typing instead
			if len(fields[i].Options) >= e.settings.MaxOptions {
				fields[i].Options = nil
			}
		}
	}

	// the resume goes first: some ATSs read it and overwrite the other fields
	toResolve := make([]Field, 0, len(fields))
	for _, f := range fields {
		if f.Key != KeyResume {
			toResolve = append(toResolve, f)
			continue
		}

		if err := e.upload(page, f, in.ResumePath); err != nil {
			result.Notes = append(result.Notes, "resume upload failed: "+err.Error())
			if f.Required {
				result.Missing = append(result.Missing, f)
			}
			continue
		}

		result.Filled = append(result.Filled, FilledField{
			Label: f.Label, Value: filepath.Base(in.ResumePath), Source: sourceResume, Required: f.Required,
		})
		if err := sleep(ctx, e.settings.Settle); err != nil {
			return nil, err
		}
	}

	resolution := in.Resolver.Resolve(ctx, toResolve)
	result.Missing = append(result.Missing, resolution.Missing...)

	for _, f := range toResolve {
		v, ok := resolution.Values[f.Ref]
		if !ok {
			continue
		}

		if err := e.fill(ctx, page, f, &v); err != nil {
			result.Notes = append(result.Notes, fmt.Sprintf("could not fill %q: %v", f.Label, err))
			if f.Required {
				result.Missing = append(result.Missing, f)
			}
			continue
		}

		if spec.afterFill != nil {
			spec.afterFill(ctx, page, f)
		}

		result.Filled = append(result.Filled, FilledField{Label: f.Label, Value: displayValue(v), Source: v.Source, Required: f.Required})
	}

	result.Missing = append(result.Missing, e.stillEmpty(page, fields, result.Missing)...)

	return fields, nil
}

// fill puts v into the field; for a searched dropdown answered by an alternate, v.Text becomes that alternate.
func (e engine) fill(ctx context.Context, page *rod.Page, f Field, v *Value) error {
	el, err := e.act(page).Element(refSelector(f.Ref))
	if err != nil {
		return err
	}

	_ = el.ScrollIntoView()

	switch f.Kind {
	case KindText, KindTextarea:
		if err := el.SelectAllText(); err != nil {
			return err
		}
		return el.Input(v.Text)
	case KindSelect:
		return expectTrue(e.act(page), selectJS, f.Ref, v.Text)
	case KindRadio:
		return expectTrue(e.act(page), tickJS, f.Ref, []string{v.Text})
	case KindCheckbox:
		choices := v.Choices
		if len(choices) == 0 {
			choices = []string{v.Text}
		}
		return expectTrue(e.act(page), tickJS, f.Ref, choices)
	case KindCombobox:
		var err error
		for _, text := range append([]string{v.Text}, v.Alternates...) {
			if err = e.pickCombobox(ctx, page, el, f, text); err == nil {
				v.Text = text
				return nil
			}
		}
		return err
	default:
		return fmt.Errorf("cannot fill a %s field", f.Kind)
	}
}

func (e engine) upload(page *rod.Page, f Field, path string) error {
	if path == "" {
		return errors.New("no resume file")
	}

	el, err := e.act(page).Element(refSelector(f.Ref))
	if err != nil {
		return err
	}

	return el.SetFiles([]string{path})
}

// comboOptions opens a dropdown, reads its options and closes it again. Dropdowns that
// load options as you type return none.
func (e engine) comboOptions(ctx context.Context, page *rod.Page, f Field) []string {
	el, err := e.act(page).Element(refSelector(f.Ref))
	if err != nil {
		return nil
	}

	_ = el.ScrollIntoView()
	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return nil
	}

	_ = sleep(ctx, e.settings.OptionWait)

	var options []string
	_ = evalJSON(e.act(page), &options, optionsJS, f.Ref, e.settings.MaxOptions)
	_ = e.act(page).Keyboard.Type(input.Escape)

	return options
}

// pickCombobox types the answer, then clicks the option that means it.
func (e engine) pickCombobox(ctx context.Context, page *rod.Page, el *rod.Element, f Field, text string) error {
	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}

	if err := el.Input(text); err != nil {
		return err
	}

	// dropdowns that search a server (city pickers) need a few waits before options show
	var options []string
	for range optionPolls {
		if err := sleep(ctx, e.settings.OptionWait); err != nil {
			return err
		}
		if err := evalJSON(e.act(page), &options, optionsJS, f.Ref, e.settings.MaxOptions); err != nil {
			return err
		}
		if len(options) > 0 {
			break
		}
	}

	choice, ok := PickOption(options, text)
	if !ok {
		_ = e.act(page).Keyboard.Type(input.Escape)
		shown := strings.Join(options[:min(len(options), maxShownOptions)], " / ")
		return fmt.Errorf("no option matches %q (saw %d: %s)", text, len(options), shown)
	}

	if err := expectTrue(e.act(page), markOptionJS, f.Ref, choice); err != nil {
		return err
	}

	option, err := e.act(page).Element(`[data-aa-pick="1"]`)
	if err != nil {
		return err
	}

	return option.Click(proto.InputMouseButtonLeft, 1)
}

// stillEmpty finds required fields that are empty after filling (a fill that did not stick).
func (e engine) stillEmpty(page *rod.Page, fields []Field, known []Field) []Field {
	skip := map[string]bool{}
	for _, f := range known {
		skip[f.Ref] = true
	}

	var refs []string
	for _, f := range fields {
		if f.Required && f.Key != KeyResume && !skip[f.Ref] {
			refs = append(refs, f.Ref)
		}
	}

	var empty []string
	if len(refs) == 0 || evalJSON(e.act(page), &empty, emptyJS, refs) != nil {
		return nil
	}

	var missing []Field
	for _, f := range fields {
		for _, ref := range empty {
			if f.Ref == ref {
				missing = append(missing, f)
			}
		}
	}

	return missing
}

func (e engine) screenshot(page *rod.Page) []byte {
	quality := e.settings.ScreenshotQuality
	shot, err := e.act(page).Screenshot(true, &proto.PageCaptureScreenshot{Format: proto.PageCaptureScreenshotFormatJpeg, Quality: &quality})
	if err != nil {
		return nil
	}

	return shot
}

const (
	selectJS = `(ref, wanted) => {
		const el = document.querySelector('[data-aa="' + ref + '"]');
		for (const o of el.options) {
			if (o.text.replace(/\s+/g, ' ').trim() === wanted) {
				el.value = o.value;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('change', { bubbles: true }));
				return true;
			}
		}
		return false;
	}`
	tickJS = `(ref, wanted) => {
		const els = Array.from(document.querySelectorAll('[data-aa="' + ref + '"]'));
		let done = 0;
		for (const w of wanted) {
			const el = els.find((e) => e.getAttribute('data-aa-label') === w);
			if (!el) continue;
			if (!el.checked) el.click();
			done++;
		}
		return done === wanted.length;
	}`
	optionsJS = `(ref, max) => {
		const el = document.querySelector('[data-aa="' + ref + '"]');
		const list = document.getElementById(el.getAttribute('aria-controls') || '') ||
			document.getElementById('react-select-' + el.id + '-listbox');
		const scope = list || document;
		return JSON.stringify(Array.from(scope.querySelectorAll('[role=option]'))
			.filter((o) => o.offsetParent !== null)
			.map((o) => (o.innerText || '').replace(/\s+/g, ' ').trim()).filter(Boolean).slice(0, max));
	}`
	markOptionJS = `(ref, wanted) => {
		document.querySelectorAll('[data-aa-pick]').forEach((o) => o.removeAttribute('data-aa-pick'));
		const el = document.querySelector('[data-aa="' + ref + '"]');
		const list = document.getElementById(el.getAttribute('aria-controls') || '') ||
			document.getElementById('react-select-' + el.id + '-listbox');
		const scope = list || document;
		const option = Array.from(scope.querySelectorAll('[role=option]'))
			.find((o) => o.offsetParent !== null && (o.innerText || '').replace(/\s+/g, ' ').trim() === wanted);
		if (!option) return false;
		option.setAttribute('data-aa-pick', '1');
		return true;
	}`
	emptyJS = `(refs) => JSON.stringify(refs.filter((ref) => {
		const els = Array.from(document.querySelectorAll('[data-aa="' + ref + '"]'));
		if (!els.length) return false;
		const el = els[0];
		const type = (el.type || '').toLowerCase();
		if (type === 'radio' || type === 'checkbox') return !els.some((e) => e.checked);
		if (type === 'file') return !(el.files && el.files.length);
		if (el.getAttribute('role') === 'combobox') {
			let node = el.parentElement;
			for (let i = 0; i < 6 && node; i++, node = node.parentElement) {
				if (node.querySelector('[class*=single-value], [class*=multi-value]')) return false;
			}
		}
		return !el.value || !el.value.trim();
	}))`
)

// act gives one browser action its own deadline (BROWSER_ACTIONTIMEOUTSECONDS).
func (e engine) act(page *rod.Page) *rod.Page {
	if e.settings.ActionTimeout <= 0 {
		return page
	}

	return page.Timeout(e.settings.ActionTimeout)
}

func refSelector(ref string) string {
	return `[data-aa="` + ref + `"]`
}

func displayValue(v Value) string {
	if len(v.Choices) > 0 {
		return strings.Join(v.Choices, ", ")
	}

	return v.Text
}

// evalJSON runs a script that returns JSON.stringify(...) and decodes it into out.
func evalJSON(page *rod.Page, out any, js string, args ...any) error {
	res, err := page.Eval(js, args...)
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(res.Value.Str()), out)
}

func expectTrue(page *rod.Page, js string, args ...any) error {
	res, err := page.Eval(js, args...)
	if err != nil {
		return err
	}

	if !res.Value.Bool() {
		return errors.New("option not found on the form")
	}

	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

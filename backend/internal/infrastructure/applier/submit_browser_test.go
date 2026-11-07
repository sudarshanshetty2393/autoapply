package applier

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// practiceForm imitates a Greenhouse application form; ?mode= sets how Submit answers.
const practiceForm = `<!doctype html><html><body>
<form id="application-form" onsubmit="return answer(event)">
  <label for="first_name">First Name *</label><input id="first_name" name="first_name" required>
  <label for="email">Email *</label><input id="email" name="email" type="email" required>
  <div id="errors"></div>
  <button type="submit">Submit application</button>
</form>
<script>
function answer(e) {
  e.preventDefault();
  const mode = new URLSearchParams(location.search).get('mode');
  if (mode === 'ok') { setTimeout(() => location.href = '/thanks', 300); }
  if (mode === 'errors') { document.getElementById('errors').innerHTML = '<p class="error">Email is invalid</p>'; }
  if (mode === 'captcha') {
    const f = document.createElement('iframe');
    f.setAttribute('src', '/blank?recaptcha/api2/bframe');
    f.style.width = '400px'; f.style.height = '500px';
    document.body.appendChild(f);
  }
  if (mode === 'code') {
    document.body.insertAdjacentHTML('beforeend', '<p>We sent a code to your email. Enter the code to finish.</p><input name="security_code">');
  }
  return false;
}
</script></body></html>`

type fixedResolver map[string]string

func (r fixedResolver) Resolve(_ context.Context, fields []Field) Resolution {
	res := Resolution{Values: map[string]Value{}}
	for _, f := range fields {
		if v, ok := r[f.Label]; ok {
			res.Values[f.Ref] = Value{Text: v, Source: "profile"}
		} else if f.Required {
			res.Missing = append(res.Missing, f)
		}
	}
	return res
}

func TestSubmitOnPracticeForms(t *testing.T) {
	if os.Getenv("TEST_BROWSER") != "1" {
		t.Skip("set TEST_BROWSER=1 to submit practice forms in a browser")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/thanks":
			_, _ = fmt.Fprint(w, `<html><body><h1>Thank you for applying!</h1><p>We've received your application.</p></body></html>`)
		case "/blank":
			_, _ = fmt.Fprint(w, `<html><body>challenge</body></html>`)
		default:
			_, _ = fmt.Fprint(w, practiceForm)
		}
	}))
	defer srv.Close()

	bin, ok := launcher.LookPath()
	if !ok {
		t.Skip("no Chrome found")
	}
	browser := rod.New().ControlURL(launcher.New().Bin(bin).Headless(true).MustLaunch()).MustConnect()
	defer browser.MustClose()

	g := NewGreenhouse(Settings{
		PageTimeout: 20 * time.Second, ActionTimeout: 10 * time.Second, Settle: 200 * time.Millisecond,
		OptionWait: 300 * time.Millisecond, ScreenshotQuality: 50, MaxOptions: 200, SubmitWait: 6 * time.Second,
	})
	answers := fixedResolver{"First Name": "Asha", "Email": "asha@example.test"}

	for mode, want := range map[string]Outcome{
		"ok": OutcomeSubmitted, "errors": OutcomeRefused, "captcha": OutcomeCaptcha, "code": OutcomeEmailCode, "silent": OutcomeUnsure,
	} {
		t.Run(mode, func(t *testing.T) {
			page := browser.MustPage()
			defer page.MustClose()

			res, err := g.Apply(context.Background(), page, ApplyInput{FormURL: srv.URL + "/?mode=" + mode, Resolver: answers, Submit: true})
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if res.Outcome != want {
				t.Fatalf("outcome = %s, want %s (notes %v)", res.Outcome, want, res.Notes)
			}
			if mode == "errors" && !strings.Contains(strings.Join(res.Notes, ";"), "Email is invalid") {
				t.Errorf("notes should carry the form's error: %v", res.Notes)
			}
			if mode == "ok" && !strings.HasSuffix(res.FinalURL, "/thanks") {
				t.Errorf("final url = %q", res.FinalURL)
			}
			if len(res.Screenshot) == 0 {
				t.Error("no screenshot after submit")
			}
		})
	}

	// a dry run on the same form never clicks Submit
	page := browser.MustPage()
	defer page.MustClose()
	res, err := g.Apply(context.Background(), page, ApplyInput{FormURL: srv.URL + "/?mode=ok", Resolver: answers})
	if err != nil || res.Outcome != OutcomeFilled || strings.Contains(page.MustInfo().URL, "/thanks") {
		t.Fatalf("dry run: outcome %s, err %v, url %s", res.Outcome, err, page.MustInfo().URL)
	}

	// a required field without an answer: never submitted
	page2 := browser.MustPage()
	defer page2.MustClose()
	res, err = g.Apply(context.Background(), page2, ApplyInput{FormURL: srv.URL + "/?mode=ok", Resolver: fixedResolver{"First Name": "Asha"}, Submit: true})
	if err != nil || res.Outcome != OutcomeNeedsInput || strings.Contains(page2.MustInfo().URL, "/thanks") {
		t.Fatalf("incomplete form: outcome %s, err %v, url %s", res.Outcome, err, page2.MustInfo().URL)
	}
}

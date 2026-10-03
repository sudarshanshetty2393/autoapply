package apply

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/browser"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

// TestLiveDryRun fills real application forms in headless Chrome with a made-up profile and
// never submits (handlers cannot). Run with TEST_BROWSER=1; set APPLY_TEST_FORMS to
// "company|url,company|url" to try other forms and APPLY_TEST_SHOTS to a folder for screenshots.
func TestLiveDryRun(t *testing.T) {
	if os.Getenv("TEST_BROWSER") != "1" {
		t.Skip("set TEST_BROWSER=1 to fill real forms in a browser")
	}

	forms := os.Getenv("APPLY_TEST_FORMS")
	if forms == "" {
		forms = "Affirm|https://job-boards.greenhouse.io/embed/job_app?for=affirm&token=7833952003," +
			"Meesho|https://jobs.lever.co/meesho/7bb1de7e-8756-412b-8c71-0ba40863edc8/apply"
	}

	dir := t.TempDir()
	resumePath := filepath.Join(dir, "Test Candidate Resume.pdf")
	if err := os.WriteFile(resumePath, testutil.MakePDF("Test Candidate", "Backend engineer, Go, PostgreSQL"), 0o600); err != nil {
		t.Fatal(err)
	}

	pool := browser.NewPool(config.BrowserConfig{
		MaxPages: 1, Headless: true, PageTimeoutSeconds: 120, ViewportWidth: 1280, ViewportHeight: 900,
	})
	defer pool.Close()

	settings := applier.Settings{PageTimeout: 90 * time.Second, ActionTimeout: 20 * time.Second, Settle: 2500 * time.Millisecond, OptionWait: 700 * time.Millisecond, ScreenshotQuality: 60, MaxOptions: 300}
	handlers := map[string]applier.Applier{"greenhouse": applier.NewGreenhouse(settings), "lever": applier.NewLever(settings)}

	for _, form := range strings.Split(forms, ",") {
		company, url, _ := strings.Cut(form, "|")
		handler := handlers["greenhouse"]
		if strings.Contains(url, "lever.co") {
			handler = handlers["lever"]
		}

		t.Run(company, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()

			page, release, err := pool.Acquire(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer release()

			result, err := handler.Apply(ctx, page, applier.ApplyInput{FormURL: url, ResumePath: resumePath, Resolver: liveMapper(company)})
			if err != nil {
				t.Fatalf("apply: %v", err)
			}

			t.Logf("outcome %s, final url %s", result.Outcome, result.FinalURL)
			for _, f := range result.Filled {
				t.Logf("  filled  %-55.55q = %-30.30q (%s)", f.Label, f.Value, f.Source)
			}
			for _, f := range result.Missing {
				t.Logf("  MISSING %-55.55q [%s] options=%.120q", f.Label, f.Kind, strings.Join(f.Options, " / "))
			}
			for _, n := range result.Notes {
				t.Logf("  note: %s", n)
			}

			if shots := os.Getenv("APPLY_TEST_SHOTS"); shots != "" && len(result.Screenshot) > 0 {
				_ = os.WriteFile(filepath.Join(shots, company+".jpg"), result.Screenshot, 0o600)
			}

			if result.Outcome == applier.OutcomeSubmitted {
				t.Fatal("a dry run must never submit")
			}
			if len(result.Filled) == 0 {
				t.Fatal("nothing was filled")
			}
		})
	}
}

func liveMapper(company string) *mapper {
	s := func(v string) *string { return &v }
	b := func(v bool) *bool { return &v }
	i := func(v int) *int { return &v }
	f := func(v float64) *float64 { return &v }

	return &mapper{
		profile: entity.Profile{
			FullName: s("Test Candidate"), ContactEmail: s("candidate@example.test"), PhoneCountryCode: s("+91"),
			PhoneNumber: s("9000000000"), CurrentCity: s("Bengaluru"), LinkedinURL: s("https://www.linkedin.com/in/test-candidate"),
			GithubURL: s("https://github.com/test-candidate"), CurrentCompany: s("Acme"), CurrentTitle: s("Software Engineer"),
			TotalExpMonths: i(36), CurrentCtcLpa: f(18), ExpectedCtcLpa: f(25), NoticePeriodDays: i(30),
			WillingToRelocate: b(true), NeedsSponsorship: b(false), Gender: s("PREFER_NOT_TO_SAY"),
			Ethnicity: preferNotToSay, DisabilityStatus: preferNotToSay, VeteranStatus: preferNotToSay,
		},
		answers: []entity.Answer{
			{Key: "source", Question: "How did you hear about this job?", Type: answertypeenum.TEXT, Value: "LinkedIn"},
			{Key: "employed_before", Question: "Have you previously been employed at this company?", Type: answertypeenum.YES_NO, Value: "No"},
			{
				Key: "applied_before", Question: "Have you applied here before?", Type: answertypeenum.YES_NO, Value: "No",
				Options: pq.StringArray{},
			},
		},
		skillYears: map[string]float64{"go": 3},
		company:    company,
		threshold:  0.6,
	}
}

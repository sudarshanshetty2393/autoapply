package discover

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/job"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// silent fails when a response tells anything a locked job hides.
func silent(t *testing.T, where string, response any) {
	t.Helper()
	raw, err := json.Marshal(response)
	must(t, err)
	for _, secret := range []string{"ephyrtest", "Backend Engineer", "Account Executive", "example.test", "GREENHOUSE", "Kafka", "Salesforce"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("%s tells %q: %s", where, secret, raw)
		}
	}
}

func TestLockedJobsTellNothing(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.JOB_VIEWS, 1))
	me, good, senior := e.user.ID, e.jobs["good"].ID, e.jobs["senior"].ID

	list, err := e.svc.List(ctx, me, ListRequest{Text: "backend", Kinds: "BACKEND"})
	ok(t, err)
	found := 0
	for _, c := range list.Jobs {
		if c.Id != good && c.Id != senior {
			continue // the database may hold other jobs
		}
		found++
		if !c.Locked || c.Kind != "BACKEND" || len(c.Cities) != 1 || c.Cities[0] != "Bengaluru" || c.Fit == 0 {
			t.Errorf("locked card %+v", c)
		}
		silent(t, "the list", c)
	}
	if found != 2 {
		t.Errorf("%d of the 2 locked jobs listed", found)
	}

	// asking for a company by id, name or following it must not tell which jobs are its own
	ok(t, e.repo.CompanyFollowRepository.Set(ctx, me, e.company.ID, true, nil))
	for name, req := range map[string]ListRequest{
		"company id": {CompanyId: e.company.ID}, "company name": {Text: "zephyrtest"}, "followed": {Followed: true},
	} {
		if got, err := e.svc.List(ctx, me, req); err != nil || got.Total != 0 {
			t.Errorf("by %s: %d jobs, %v", name, got.Total, err)
		}
	}

	d, err := e.svc.Get(ctx, me, good)
	ok(t, err)
	if !d.Locked {
		t.Error("the page of a locked job is open")
	}
	silent(t, "the page", d)

	// every way to use a locked job refuses
	_, pick := e.svc.Pick(ctx, me, good)
	_, review := e.svc.Review(ctx, me, good)
	_, draft := e.svc.Draft(ctx, me, good, DraftRequest{Kind: llm.DraftWhyRole})
	_, read := job.NewJobService(e.repo.JobRepository, e.repo.CompanyRepository, e.svc.plans).GetJob(ctx, me, good)
	for name, err := range map[string]httperror.AppError{
		"save": e.svc.Save(ctx, me, good, true), "pick": pick, "review": review, "draft": draft, "read": read,
	} {
		if err == nil || err.Code != httperror.PAYMENT_REQUIRED {
			t.Errorf("%s of a locked job: %v", name, err)
		}
	}
	companies := company.NewCompanyService(e.repo.CompanyRepository, e.repo.UserCompanyPrefRepository, e.repo.JobRepository,
		e.repo.Transactor, nil, nil, nil, nil, e.svc.plans, company.Settings{})
	detail, err := companies.GetCompany(ctx, me, e.company.ID)
	ok(t, err)
	if len(detail.Jobs) != 0 || !detail.JobsLocked {
		t.Errorf("the company page lists %d locked jobs", len(detail.Jobs))
	}

	// opening spends one view, once; the next job stays locked
	for range 2 {
		d, err = e.svc.Open(ctx, me, good)
		ok(t, err)
		if d.Locked || d.Company == "" || d.Title != "Backend Engineer" {
			t.Fatalf("opened: %+v", d)
		}
	}
	if _, err := e.svc.Open(ctx, me, senior); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("a second job on one view: %v", err)
	}
	if got := e.list(t, ListRequest{}); got != "good" { // by company: only the opened one
		t.Errorf("the company's opened jobs: %q", got)
	}
	ok(t, e.svc.Save(ctx, me, good, true))
	if detail, _ = companies.GetCompany(ctx, me, e.company.ID); len(detail.Jobs) != 1 || !detail.JobsLocked {
		t.Errorf("the company page: %d jobs, more locked %v", len(detail.Jobs), detail.JobsLocked)
	}
}

func TestFreeHasNoPaidExtras(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	me, good := e.user.ID, e.jobs["good"].ID
	plantest.Give(t, e.tx, me, planenum.FREE)
	d, err := e.svc.Open(ctx, me, good)
	ok(t, err)
	if len(d.People) != 0 || d.CanReview || d.DraftsLeft != 0 {
		t.Errorf("Free got people %d, review %v, drafts %d", len(d.People), d.CanReview, d.DraftsLeft)
	}
	_, review := e.svc.Review(ctx, me, good)
	_, draft := e.svc.Draft(ctx, me, good, DraftRequest{Kind: llm.DraftWhyRole})
	for name, err := range map[string]httperror.AppError{
		"follow": e.svc.Follow(ctx, me, e.company.ID, true), "review": review, "draft": draft,
	} {
		if err == nil || err.Code != httperror.PAYMENT_REQUIRED {
			t.Errorf("%s on Free: %v", name, err)
		}
	}

	// a picked job is one of the 10 matches; when picking fails nothing is spent
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.MATCH_VIEWS, 1))
	if _, err := e.svc.Pick(ctx, me, good); err != nil {
		t.Fatal(err.Message)
	}
	if _, err := e.svc.Pick(ctx, me, e.jobs["senior"].ID); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("a second pick: %v", err)
	}
	var n int64
	must(t, e.tx.Model(&entity.UserJobMatch{}).Where("user_id = ?", me).Count(&n).Error)
	if n != 1 {
		t.Errorf("%d matches after a refused pick, want 1", n)
	}
}

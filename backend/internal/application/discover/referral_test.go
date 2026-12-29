package discover

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

func profiles(names ...string) []llm.Person {
	kinds := []string{llm.PersonRecruiter, llm.PersonManager, llm.PersonTeam, llm.PersonTeam, llm.PersonOther, llm.PersonTeam}
	out := []llm.Person{}
	for i, n := range names {
		out = append(out, llm.Person{URL: "https://www.linkedin.com/in/" + strings.ToLower(n), Name: n + " Rao", Kind: kinds[i%len(kinds)]})
	}
	return out
}

func namesOf(r ReferralResponse) string {
	out := []string{}
	for _, p := range r.People {
		out = append(out, p.FirstName)
	}
	return strings.Join(out, " ")
}

func (e *env) referralsLeft(t *testing.T, userId string) int {
	t.Helper()
	left, err := e.svc.plans.Left(t.Context(), userId, featureenum.REFERRALS, "")
	ok(t, err)
	return left.Credits
}

func TestAReferralUsesOneCreditPerJob(t *testing.T) {
	e := newEnv(t)
	ctx, me, id := t.Context(), e.user.ID, e.jobs["good"].ID
	e.ai.people = profiles("Asha", "Bela", "Chetan", "Dev", "Esha", "Farah")
	e.svc.settings.Referral.Hidden = []string{"farah"}
	if d, err := e.svc.Get(ctx, me, id); err != nil || d.Referral != nil {
		t.Fatalf("before asking: %+v %v", d.Referral, err)
	}

	r, err := e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if namesOf(r) != "Chetan Asha Dev Bela" || !r.Enough || r.RewritesLeft != 3 || e.referralsLeft(t, me) != 10 {
		t.Fatalf("%s, %d left: %+v", namesOf(r), e.referralsLeft(t, me), r)
	}
	if !strings.Contains(r.Message, "Kafka consumers in Java") || strings.Contains(r.Message, "Kubernetes") ||
		!strings.Contains(r.Message, e.jobs["good"].ApplyURL) || strings.Contains(r.Message, "arjun@example.test") {
		t.Errorf("message %q", r.Message)
	}

	// the fact check took a sentence out of the note, so a plain one that names the role is used
	if r.Note != "I'm applying for the "+e.jobs["good"].Title+" role at Zephyrtest and think I could be a good fit. Would you be open to referring me?" {
		t.Errorf("note %q", r.Note)
	}
	if n := plainNote(strings.Repeat("Engineer ", 20), "Acme"); !strings.HasPrefix(n, "I'm applying for a role at Acme") {
		t.Errorf("long title: %q", n)
	}

	// again, on another day of use: the same people, no search, no credit
	_, err = e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if e.ai.searches != 1 || e.referralsLeft(t, me) != 10 {
		t.Errorf("%d searches, %d left", e.ai.searches, e.referralsLeft(t, me))
	}

	// a wrong person makes room for the next one found
	r, err = e.svc.MarkPerson(ctx, me, id, MarkPersonRequest{PersonId: "asha", Status: "WRONG"})
	ok(t, err)
	if namesOf(r) != "Chetan Dev Bela Esha" {
		t.Errorf("after a wrong person: %s", namesOf(r))
	}
	r, err = e.svc.MarkPerson(ctx, me, id, MarkPersonRequest{PersonId: "dev", Status: "ASKED"})
	ok(t, err)
	if r.People[1].Status != "ASKED" || r.People[1].StatusAt == nil {
		t.Errorf("asked: %+v", r.People[1])
	}
	if _, err := e.svc.MarkPerson(ctx, me, id, MarkPersonRequest{PersonId: "nobody", Status: "ASKED"}); err == nil {
		t.Error("marked someone who isn't there")
	}

	r, err = e.svc.EditReferral(ctx, me, id, ReferralTexts{Message: "Mine", Note: "Short"})
	ok(t, err)
	d, err := e.svc.Get(ctx, me, id)
	ok(t, err)
	if r.Message != "Mine" || d.Referral == nil || d.Referral.Note != "Short" || namesOf(*d.Referral) != "Chetan Dev Bela Esha" {
		t.Errorf("kept %+v", d.Referral)
	}

	for range 3 {
		r, err = e.svc.RewriteReferral(ctx, me, id)
		ok(t, err)
	}
	if r.RewritesLeft != 0 || r.Message == "Mine" || e.referralsLeft(t, me) != 10 {
		t.Errorf("rewritten: %+v", r)
	}
	if _, err := e.svc.RewriteReferral(ctx, me, id); err == nil || err.Message != MsgRewritesUsed {
		t.Errorf("a fourth rewrite: %v", err)
	}

	e.svc.settings.Referral.Hidden = []string{"farah", "dev"} // asked to be left out after the list was made
	d, err = e.svc.Get(ctx, me, id)
	ok(t, err)
	if namesOf(*d.Referral) != "Chetan Bela Esha" {
		t.Errorf("hidden later: %s", namesOf(*d.Referral))
	}

	// nobody else sees or changes it
	if _, err := e.svc.MarkPerson(ctx, e.other.ID, id, MarkPersonRequest{PersonId: "dev", Status: "ASKED"}); err == nil ||
		err.Code != httperror.NOT_FOUND {
		t.Errorf("another user: %v", err)
	}
}

func TestTooFewPeopleCostNothing(t *testing.T) {
	e := newEnv(t)
	ctx, me, id := t.Context(), e.user.ID, e.jobs["good"].ID
	e.ai.people = profiles("Asha")
	r, err := e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if r.Enough || namesOf(r) != "Asha" || r.Message == "" || e.referralsLeft(t, me) != 11 {
		t.Fatalf("%+v, %d left", r, e.referralsLeft(t, me))
	}

	// looking again the same day doesn't search again; a day later it does, and then it counts
	e.ai.people = profiles("Asha", "Bela")
	r, err = e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if r.Enough || e.ai.searches != 1 {
		t.Errorf("searched again at once: %d", e.ai.searches)
	}
	e.svc.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	drafts := e.ai.drafts
	r, err = e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if !r.Enough || e.ai.searches != 2 || e.ai.drafts != drafts || e.referralsLeft(t, me) != 10 {
		t.Errorf("a day later: %+v, %d searches, %d drafts, %d left", r, e.ai.searches, e.ai.drafts-drafts, e.referralsLeft(t, me))
	}
}

func TestAReferralThatFailsCostsNothing(t *testing.T) {
	e := newEnv(t)
	ctx, me, id := t.Context(), e.user.ID, e.jobs["good"].ID
	e.ai.people, e.ai.err = profiles("Asha", "Bela"), context.DeadlineExceeded
	if _, err := e.svc.AskReferral(ctx, me, id); err == nil || err.Code != httperror.SERVICE_UNAVAILABLE || e.referralsLeft(t, me) != 11 {
		t.Errorf("no texts: %v, %d left", err, e.referralsLeft(t, me))
	}

	// a search that failed isn't kept as "nobody there": the texts come, and asking again looks again
	e.ai.err, e.ai.searchErr = nil, errors.New("down")
	r, err := e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if r.Enough || r.Message == "" || e.referralsLeft(t, me) != 11 {
		t.Errorf("no search: %+v", r)
	}
	e.ai.searchErr = nil
	r, err = e.svc.AskReferral(ctx, me, id)
	ok(t, err)
	if !r.Enough || e.referralsLeft(t, me) != 10 {
		t.Errorf("after a failed search: %+v", r)
	}
}

func TestReferralLimits(t *testing.T) {
	e := newEnv(t)
	ctx, me := t.Context(), e.user.ID
	e.ai.people = profiles("Asha", "Bela")
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.REFERRALS, 1))
	_, err := e.svc.AskReferral(ctx, me, e.jobs["good"].ID)
	ok(t, err)
	if _, err := e.svc.AskReferral(ctx, me, e.jobs["senior"].ID); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("a second job on one credit: %v", err)
	}
	_, err = e.svc.AskReferral(ctx, me, e.jobs["good"].ID) // the first stays open
	ok(t, err)

	e.svc.plans = plantest.New(e.tx)
	must(t, e.tx.Where("1 = 1").Delete(&entity.PeopleSearch{}).Error)
	e.svc.settings.Referral.MaxSearchesPerDay = 0
	if _, err := e.svc.AskReferral(ctx, me, e.jobs["senior"].ID); err == nil || err.Message != MsgSearchesSpent {
		t.Errorf("over the day's searches: %v", err)
	}

	plantest.Give(t, e.tx, me, planenum.FREE)
	for _, id := range []string{e.jobs["good"].ID, e.jobs["senior"].ID} {
		_, err := e.svc.Open(ctx, me, id)
		ok(t, err)
	}
	if _, err := e.svc.AskReferral(ctx, me, e.jobs["senior"].ID); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("Free: %v", err)
	}
	if _, err := e.svc.RewriteReferral(ctx, me, e.jobs["good"].ID); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("Free rewrote: %v", err)
	}
}

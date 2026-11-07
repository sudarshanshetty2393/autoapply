package apply

import (
	"context"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

func (f *fixture) setDryRun(t *testing.T, on bool) {
	t.Helper()
	controls, err := f.controls.GetOrCreate(context.Background(), f.user.ID)
	must(t, err)
	controls.DryRun = on
	_, saveErr := f.repo.UserControlsRepository.Save(context.Background(), controls, nil)
	must(t, saveErr)
}

func (f *fixture) setMatchStatus(t *testing.T, status matchstatusenum.MatchStatus) {
	t.Helper()
	must(t, f.tx.Model(&entity.UserJobMatch{}).Where("id = ?", f.match.ID).Update("status", status).Error)
}

func (f *fixture) submitNow(t *testing.T) {
	t.Helper()
	must(t, f.svc.RunAttempt(context.Background(), AttemptRequest{
		UserId: f.user.ID, MatchId: f.match.ID, Manual: true, Final: true, SubmitNow: true,
	}))
}

// Nothing is submitted unless every lock is open: the server switch, the handler's support, and either the
// user's dry run off (the queue) or the user's own "Submit for real" on one job.
func TestSubmitNeedsEveryLockOpen(t *testing.T) {
	cases := []struct {
		name          string
		serverOn      bool
		dryRun        bool
		handlerSubmit bool
		submitNow     bool
		wantSubmit    bool
		wantAttempt   bool
	}{
		{"server switch off", false, false, true, false, false, true},
		{"dry run on", true, true, true, false, false, true},
		{"handler can't submit", true, false, false, false, false, true},
		{"live: every lock open", true, false, true, false, true, true},
		{"submit for real with dry run on", true, true, true, true, true, true},
		{"submit for real, server switch off", false, true, true, true, false, false},
		{"submit for real, handler can't submit", true, true, false, true, false, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.svc.settings.SubmitEnabled = c.serverOn
			f.form.canSubmit = c.handlerSubmit
			f.setDryRun(t, c.dryRun)

			if c.submitNow {
				f.setMatchStatus(t, matchstatusenum.DRY_RUN)
				f.submitNow(t)
			} else {
				must(t, f.run(t, false))
			}

			if !c.wantAttempt {
				if f.form.calls != 0 || len(f.attempts(t)) != 0 {
					t.Fatalf("no form should be opened, got %d calls", f.form.calls)
				}
				return
			}
			if len(f.form.submits) != 1 || f.form.submits[0] != c.wantSubmit {
				t.Fatalf("submit = %v, want %t", f.form.submits, c.wantSubmit)
			}
		})
	}
}

func TestConfirmedAndUnsureSubmissionsAreAppliedAndNeverRetried(t *testing.T) {
	for _, c := range []struct {
		outcome applier.Outcome
		note    string
		reason  string
	}{
		{applier.OutcomeSubmitted, applier.NoteSubmitted, reasonSubmitted},
		{applier.OutcomeUnsure, applier.NoteUnsure, reasonUnsure},
	} {
		t.Run(string(c.outcome), func(t *testing.T) {
			f := setup(t)
			f.svc.settings.SubmitEnabled, f.form.canSubmit = true, true
			f.setDryRun(t, false)
			f.form.result = applier.ApplyResult{Outcome: c.outcome, Notes: []string{c.note}, Screenshot: []byte("jpeg")}

			must(t, f.run(t, false))

			m, err := f.repo.UserJobMatchRepository.GetById(context.Background(), f.user.ID, f.match.ID, nil)
			must(t, err)
			if m.Status != matchstatusenum.APPLIED || m.StatusReason == nil || *m.StatusReason != c.reason {
				t.Fatalf("match = %s (%v)", m.Status, m.StatusReason)
			}
			a := f.attempts(t)[0]
			if a.Status != attemptstatusenum.DONE || a.IsDryRun {
				t.Fatalf("attempt = %+v", a)
			}

			busy, err := f.repo.ApplyAttemptRepository.HasRunningOrSubmitted(context.Background(), f.user.ID, f.job.ID, nil)
			must(t, err)
			if !busy {
				t.Fatal("a submitted job must never be filled again")
			}

			apps, total, err := f.repo.ApplicationRepository.List(context.Background(),
				repository.ApplicationFilter{UserId: f.user.ID, Limit: 5}, nil)
			must(t, err)
			if total != 1 || apps[0].IsDryRun {
				t.Fatalf("history = %+v", apps)
			}
		})
	}
}

func TestRefusedAndEmailCodeSubmissionsGoToApplyByHand(t *testing.T) {
	for _, c := range []struct {
		outcome applier.Outcome
		notes   []string
		reason  manualreasonenum.ManualReason
		detail  string
	}{
		{applier.OutcomeRefused, []string{applier.NoteRefused + ": Email is invalid"}, manualreasonenum.SUBMIT_REFUSED, "Email is invalid"},
		{applier.OutcomeEmailCode, []string{applier.NoteEmailCode}, manualreasonenum.EMAIL_CODE, "code to your email"},
	} {
		t.Run(string(c.outcome), func(t *testing.T) {
			f := setup(t)
			f.svc.settings.SubmitEnabled, f.form.canSubmit = true, true
			f.setDryRun(t, false)
			f.form.result = applier.ApplyResult{Outcome: c.outcome, Notes: c.notes, Screenshot: []byte("jpeg")}

			must(t, f.run(t, false))

			if got := f.matchStatus(t); got != matchstatusenum.BLOCKED {
				t.Fatalf("match = %s, want BLOCKED", got)
			}
			var items []entity.ManualApplyItem
			must(t, f.tx.Where("user_id = ?", f.user.ID).Find(&items).Error)
			if len(items) != 1 || items[0].Reason != c.reason || !strings.Contains(items[0].Detail, c.detail) {
				t.Fatalf("manual items = %+v", items)
			}
		})
	}
}

func TestLiveApplyingPausesAfterRefusalsInARow(t *testing.T) {
	f := setup(t)
	f.svc.settings.SubmitEnabled, f.form.canSubmit, f.svc.settings.LiveFailureStop = true, true, 3
	notifier := &fakeNotifier{}
	f.svc.notifier = notifier
	f.setDryRun(t, false)
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeRefused, Notes: []string{applier.NoteRefused + ": Phone is required"}}

	var resume entity.Resume
	must(t, f.tx.Where("id = ?", f.match.ResumeId).First(&resume).Error)
	var version entity.ResumeVersion
	must(t, f.tx.Where("id = ?", f.match.ResumeVersionId).First(&version).Error)

	for i := range 3 {
		if i > 0 {
			f.job = f.addJob(t, atsenum.GREENHOUSE)
			f.match = f.addMatch(t, f.job, resume, version)
		}
		must(t, f.run(t, false))
		if i < 2 && f.controls.paused != "" {
			t.Fatalf("paused after %d refusals", i+1)
		}
	}

	if f.controls.paused != "3 submissions in a row were refused or unclear" || len(notifier.paused) != 1 {
		t.Fatalf("paused = %q, told %v", f.controls.paused, notifier.paused)
	}
}

func TestQueueSubmitChecks(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	f.form.canSubmit = true

	if _, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgSubmitOff {
		t.Fatalf("server switch off: err = %v", err)
	}

	f.svc.settings.SubmitEnabled = true
	if _, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgSubmitNeedsDryRun {
		t.Fatalf("no dry run yet: err = %v", err)
	}

	// a dry run that filled the whole form makes it submittable
	must(t, f.run(t, false))
	if got := f.matchStatus(t); got != matchstatusenum.DRY_RUN {
		t.Fatalf("match = %s", got)
	}
	resp, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID)
	if err != nil || resp.Message != MsgSubmitQueued {
		t.Fatalf("queue submit: %v, %v", resp, err)
	}
	last := f.q.Jobs[len(f.q.Jobs)-1]
	if args, ok := last.(queue.ApplyNowArgs); !ok || !args.Submit || args.MatchId != f.match.ID {
		t.Fatalf("queued %#v", last)
	}

	// a dry run that stopped on questions doesn't count
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{{Ref: "b", Label: "Why us?", Kind: applier.KindText, Required: true}}}
	must(t, f.svc.RunAttempt(ctx, AttemptRequest{UserId: f.user.ID, MatchId: f.match.ID, Manual: true, Final: true}))
	f.setMatchStatus(t, matchstatusenum.DRY_RUN)
	if _, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgSubmitNeedsDryRun {
		t.Fatalf("incomplete dry run: err = %v", err)
	}

	f.form.canSubmit = false
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeFilled, Filled: []applier.FilledField{{Label: "First Name", Value: "Asha"}}}
	must(t, f.svc.RunAttempt(ctx, AttemptRequest{UserId: f.user.ID, MatchId: f.match.ID, Manual: true, Final: true}))
	if _, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgSubmitNoHandler {
		t.Fatalf("handler without submit: err = %v", err)
	}
}

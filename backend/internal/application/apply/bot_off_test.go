package apply

import (
	"context"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
)

// With APPLY_BOTENABLED=false no form is opened for anyone and every approved match is in Apply by hand.
func TestBotOffListsEveryQueuedMatchAndFillsNothing(t *testing.T) {
	f := setup(t)
	f.svc.settings.BotEnabled = false
	ctx := context.Background()

	_, keka := f.companyMatch(t, atsenum.KEKA)
	must(t, f.svc.Tick(ctx))

	items := f.items(t)
	if len(items) != 2 {
		t.Fatalf("items = %d, want the bot's kind of job and the by-hand one", len(items))
	}
	for _, it := range items {
		if it.Reason != manualreasonenum.APPROVED || it.Status != manualstatusenum.PENDING {
			t.Errorf("item of match %s (keka %s) = %s %s", it.MatchId, keka.ID, it.Reason, it.Status)
		}
	}
	if len(f.q.Kinds()) != 0 {
		t.Errorf("queued %v, want nothing", f.q.Kinds())
	}

	if _, err := f.svc.QueueDryRun(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgBotOff {
		t.Errorf("dry run = %v", err)
	}
	if _, err := f.svc.QueueSubmit(ctx, f.user.ID, f.match.ID); err == nil || err.Message != MsgBotOff {
		t.Errorf("submit = %v", err)
	}
}

func TestBotOffLeavesAnAlreadyQueuedApplicationAlone(t *testing.T) {
	f := setup(t)
	f.svc.settings.BotEnabled = false

	must(t, f.run(t, false))
	if f.matchStatus(t) != matchstatusenum.QUEUED || len(f.items(t)) != 0 {
		t.Errorf("status %s, %d items: the form was opened", f.matchStatus(t), len(f.items(t)))
	}
}

func TestListApprovedIsAtOnceAndWaitsForThePrint(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	// the bot is on: its queue, not the list
	must(t, f.svc.ListApproved(ctx, f.user.ID, f.match.ID))
	if len(f.items(t)) != 0 {
		t.Fatal("listed while the bot is on")
	}

	f.svc.settings.BotEnabled = false
	setState := func(s *tailorstateenum.TailorState) {
		if err := f.tx.Table("user_job_matches").Where("id = ?", f.match.ID).Update("tailored_state", s).Error; err != nil {
			t.Fatal(err)
		}
	}
	printing, ready := tailorstateenum.PRINTING, tailorstateenum.READY
	setState(&printing)
	must(t, f.svc.ListApproved(ctx, f.user.ID, f.match.ID))
	must(t, f.svc.ListByHand(ctx))
	if len(f.items(t)) != 0 {
		t.Fatal("listed before its tailored resume was printed")
	}

	setState(&ready)
	must(t, f.svc.ListApproved(ctx, "someone-else", f.match.ID))
	if len(f.items(t)) != 0 {
		t.Fatal("another user listed it")
	}
	must(t, f.svc.ListApproved(ctx, f.user.ID, f.match.ID))
	must(t, f.svc.ListApproved(ctx, f.user.ID, f.match.ID))
	if items := f.items(t); len(items) != 1 || items[0].Reason != manualreasonenum.APPROVED {
		t.Fatalf("items = %+v", items)
	}
}

func TestBotOffKeepsAnsweredJobsInTheList(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{{Label: "Why us?", Kind: "text", Required: true}}}
	must(t, f.run(t, false))

	questions, err := f.svc.ListQuestions(ctx, f.user.ID, ListQuestionsRequest{})
	must(t, err)
	if len(questions) != 1 {
		t.Fatalf("questions = %d", len(questions))
	}

	f.svc.settings.BotEnabled = false
	resp, err := f.svc.AnswerQuestion(ctx, f.user.ID, questions[0].Id, AnswerQuestionRequest{Value: "The product"})
	must(t, err)
	items := f.items(t)
	if resp.Requeued != 0 || len(items) != 1 || items[0].Status != manualstatusenum.PENDING || items[0].Reason != manualreasonenum.APPROVED {
		t.Errorf("requeued %d, items %+v", resp.Requeued, items)
	}
}

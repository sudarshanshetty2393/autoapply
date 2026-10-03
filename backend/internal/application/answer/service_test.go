package answer

import (
	"context"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestAnswerBank(t *testing.T) {
	tx := testutil.TxDB(t)
	user := testutil.CreateUser(t, tx, "answers@example.test")
	svc := NewAnswerService(repository.NewRepository(tx).AnswerRepository, 5000)
	ctx := context.Background()

	list, err := svc.ListAnswers(ctx, user.ID)
	if err != nil || len(list) != len(DefaultAnswers) {
		t.Fatalf("defaults = %d, %+v", len(list), err)
	}

	again, _ := svc.ListAnswers(ctx, user.ID)
	if len(again) != len(DefaultAnswers) {
		t.Errorf("defaults created twice: %d", len(again))
	}

	saved, err := svc.SaveAnswer(ctx, user.ID, SaveAnswerRequest{
		Key: "about_me", Question: "Tell us about yourself", Type: answertypeenum.TEXT,
		Value: "Backend engineer", Variants: map[string]string{"Full Stack": "Full stack engineer"},
	})
	if err != nil || saved.Value != "Backend engineer" || saved.Variants["Full Stack"] == "" {
		t.Fatalf("saved = %+v %+v", saved, err)
	}

	yesNo, err := svc.SaveAnswer(ctx, user.ID, SaveAnswerRequest{Key: "is_18_plus", Question: "18+?", Type: answertypeenum.YES_NO, Value: "Yes"})
	if err != nil || len(yesNo.Options) != 2 {
		t.Fatalf("yes/no = %+v %+v", yesNo, err)
	}

	cases := []SaveAnswerRequest{
		{Key: "Bad Key", Question: "q", Type: answertypeenum.TEXT},
		{Key: "is_18_plus", Question: "q", Type: answertypeenum.YES_NO, Value: "Maybe"},
		{Key: "notice", Question: "q", Type: answertypeenum.CHOICE, Options: []string{"15", "30"}, Value: "60"},
		{Key: "notice", Question: "q", Type: answertypeenum.CHOICE, Options: []string{"only one"}},
	}
	for _, c := range cases {
		if _, err := svc.SaveAnswer(ctx, user.ID, c); err == nil || err.Code != httperror.BAD_REQUEST {
			t.Errorf("SaveAnswer(%+v) = %+v, want 400", c, err)
		}
	}

	if err := svc.DeleteAnswer(ctx, user.ID, "why_join"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAnswer(ctx, user.ID, "why_join"); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("second delete = %+v, want 404", err)
	}
}

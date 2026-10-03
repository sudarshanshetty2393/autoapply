package onboarding

import (
	"context"
	"testing"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestStatus(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "onboard@example.test")
	svc := NewOnboardingService(repo)
	ctx := context.Background()

	got, err := svc.GetStatus(ctx, user.ID)
	if err != nil || got != (StatusResponse{}) {
		t.Fatalf("new user = %+v, %v", got, err)
	}

	name, email, phone, chat := "Asha", "asha@example.test", "9000000000", int64(7)
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(tx.Create(&entity.Profile{UserId: user.ID, FullName: &name, ContactEmail: &email, PhoneNumber: &phone}).Error)
	must(tx.Create(&entity.Resume{UserId: user.ID, Name: "B", Skills: pq.StringArray{"Go"}, IsActive: true, State: "CONFIRMED"}).Error)
	must(tx.Create(&entity.SearchProfile{UserId: user.ID, Name: "S", IsEnabled: true}).Error)
	must(tx.Create(&entity.NotificationSettings{UserId: user.ID, TelegramChatId: &chat}).Error)

	got, err = svc.GetStatus(ctx, user.ID)
	if err != nil || got != (StatusResponse{Profile: true, Resume: true, SearchProfile: true, Telegram: true, Complete: true}) {
		t.Fatalf("set up user = %+v, %v", got, err)
	}
}

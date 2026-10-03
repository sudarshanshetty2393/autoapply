package maintenance

import (
	"context"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestCleanup(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "cleanup@example.test")
	now := time.Now()
	old := now.Add(-60 * 24 * time.Hour)

	rows := []any{
		&entity.Session{UserId: user.ID, TokenHash: "old-" + entity.NewID(), ExpiresAt: old, LastSeenAt: old},
		&entity.Session{UserId: user.ID, TokenHash: "live-" + entity.NewID(), ExpiresAt: now.Add(time.Hour), LastSeenAt: now},
		&entity.Notification{UserId: user.ID, Channel: "TELEGRAM", Kind: "SUMMARY", Text: "old", Status: "SENT"},
		&entity.Notification{UserId: user.ID, Channel: "TELEGRAM", Kind: "SUMMARY", Text: "new", Status: "SENT"},
		&entity.ExtensionToken{UserId: user.ID, Name: "old", TokenHash: entity.NewID(), ExpiresAt: old},
		&entity.ExtensionToken{UserId: user.ID, Name: "live", TokenHash: entity.NewID(), ExpiresAt: now.Add(time.Hour)},
	}
	for _, r := range rows {
		if err := tx.Create(r).Error; err != nil {
			t.Fatal(err)
		}
	}

	// the BaseModel hook stamps created_at, so age the old notification afterwards
	if err := tx.Exec("UPDATE notifications SET created_at = ? WHERE user_id = ? AND text = 'old'", now.Add(-200*24*time.Hour), user.ID).Error; err != nil {
		t.Fatal(err)
	}

	svc := NewMaintenanceService(repo, Settings{SessionKeep: 7 * 24 * time.Hour, NotificationKeep: 90 * 24 * time.Hour, TokenKeep: 30 * 24 * time.Hour})
	result, err := svc.Cleanup(context.Background())
	if err != nil {
		t.Fatal(err.Message)
	}

	// other tests' rows may be cleaned too; ours must be among them
	if result.Sessions < 1 || result.Notifications < 1 || result.Tokens < 1 {
		t.Fatalf("result = %+v", result)
	}

	var left int64
	tx.Model(&entity.Session{}).Where("user_id = ?", user.ID).Count(&left)
	if left != 1 {
		t.Fatalf("sessions left %d", left)
	}
	tx.Unscoped().Model(&entity.ExtensionToken{}).Where("user_id = ?", user.ID).Count(&left)
	if left != 1 {
		t.Fatalf("tokens left %d", left)
	}
}

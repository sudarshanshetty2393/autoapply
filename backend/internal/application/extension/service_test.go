package extension

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestTokenLifecycle(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	ctx := context.Background()
	user := testutil.CreateUser(t, tx, "ext@example.test")
	if _, err := NewExtensionService(repo, plantest.New(tx), Settings{MaxTokens: 2, MaxNameLength: 60}).CreateToken(ctx, user.ID,
		CreateTokenRequest{Name: "Free"}); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Fatalf("a token on Free: %v", err)
	}
	plantest.Give(t, tx, user.ID, planenum.PRO)
	svc := NewExtensionService(repo, plantest.New(tx), Settings{TokenTTL: time.Hour, MaxTokens: 2, MaxNameLength: 60})

	created, err := svc.CreateToken(ctx, user.ID, CreateTokenRequest{Name: "Chrome laptop"})
	if err != nil || !strings.HasPrefix(created.Token, tokenPrefix) {
		t.Fatalf("create: %v %+v", err, created)
	}

	stored, _ := repo.ExtensionTokenRepository.GetAllByUserId(ctx, user.ID, nil)
	if len(stored) != 1 || stored[0].TokenHash == created.Token || strings.Contains(stored[0].TokenHash, created.Token) {
		t.Fatal("only the hash may be stored")
	}

	caller, err := svc.Authenticate(ctx, created.Token)
	if err != nil || caller.UserId != user.ID || caller.TokenId != created.Id {
		t.Fatalf("auth: %v %+v", err, caller)
	}

	if _, err := svc.Authenticate(ctx, created.Token+"x"); err == nil {
		t.Fatal("a wrong token must fail")
	}

	if _, err := svc.CreateToken(ctx, user.ID, CreateTokenRequest{Name: "second"}); err != nil {
		t.Fatal(err.Message)
	}
	if _, err := svc.CreateToken(ctx, user.ID, CreateTokenRequest{Name: "third"}); err == nil {
		t.Fatal("token limit not enforced")
	}

	if _, err := svc.RevokeToken(ctx, user.ID, created.Id); err != nil {
		t.Fatal(err.Message)
	}
	if _, err := svc.Authenticate(ctx, created.Token); err == nil {
		t.Fatal("a revoked token must fail")
	}

	if e := tx.Exec("UPDATE users SET status = 'DISABLED' WHERE id = ?", user.ID).Error; e != nil {
		t.Fatal(e)
	}
	list, _ := svc.ListTokens(ctx, user.ID)
	if len(list) != 1 {
		t.Fatalf("list = %+v", list)
	}
}

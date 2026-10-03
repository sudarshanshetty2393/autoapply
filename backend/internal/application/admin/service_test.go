package admin

import (
	"context"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository/repositorytest"
)

type testEnv struct {
	svc   AdminService
	store *repositorytest.Store
	admin entity.User
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	store := repositorytest.NewStore()
	repo := store.Repository()

	env := &testEnv{
		svc:   NewAdminService(repo.UserRepository, repo.InviteRepository, repo.SessionRepository, repo.Transactor),
		store: store,
	}
	env.admin = env.user(t, "admin@gmail.com", roleenum.ADMIN)
	env.inviteRow(t, "admin@gmail.com", roleenum.ADMIN, invitestatusenum.ACCEPTED)

	return env
}

func (e *testEnv) user(t *testing.T, email string, role roleenum.Role) entity.User {
	t.Helper()

	u, err := e.store.Repository().UserRepository.Save(context.Background(),
		entity.User{Email: email, Role: role, Status: userstatusenum.ACTIVE}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return u
}

func (e *testEnv) inviteRow(t *testing.T, email string, role roleenum.Role, status invitestatusenum.InviteStatus) entity.Invite {
	t.Helper()

	i, err := e.store.Repository().InviteRepository.Save(context.Background(),
		entity.Invite{Email: email, Role: role, Status: status}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return i
}

func (e *testEnv) session(t *testing.T, userId string) entity.Session {
	t.Helper()

	s, err := e.store.Repository().SessionRepository.Save(context.Background(), entity.Session{
		UserId: userId, TokenHash: entity.NewID(), ExpiresAt: time.Now().Add(time.Hour), LastSeenAt: time.Now(),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func wantCode(t *testing.T, err httperror.AppError, code int, message string) {
	t.Helper()

	if err == nil || err.Code != code || (message != "" && err.Message != message) {
		t.Fatalf("got %+v, want %d %q", err, code, message)
	}
}

func TestCreateInvite(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	resp, err := env.svc.CreateInvite(ctx, env.admin.ID, CreateInviteRequest{Email: " Friend@Gmail.com ", Role: roleenum.USER})
	if err != nil {
		t.Fatal(err)
	}

	if resp.Email != "friend@gmail.com" || resp.Status != invitestatusenum.PENDING || resp.Role != roleenum.USER ||
		resp.InvitedBy == nil || *resp.InvitedBy != env.admin.ID {
		t.Errorf("invite = %+v", resp)
	}

	_, err = env.svc.CreateInvite(ctx, env.admin.ID, CreateInviteRequest{Email: "friend@gmail.com", Role: roleenum.ADMIN})
	wantCode(t, err, httperror.CONFLICT, MsgAlreadyInvited)
}

func TestReinviteRevoked(t *testing.T) {
	env := newTestEnv(t)
	revoked := env.inviteRow(t, "back@gmail.com", roleenum.USER, invitestatusenum.REVOKED)

	resp, err := env.svc.CreateInvite(context.Background(), env.admin.ID,
		CreateInviteRequest{Email: "back@gmail.com", Role: roleenum.ADMIN})
	if err != nil {
		t.Fatal(err)
	}

	if resp.Id != revoked.ID || resp.Status != invitestatusenum.PENDING || resp.Role != roleenum.ADMIN || resp.RevokedAt != nil {
		t.Errorf("re-invite = %+v, want same invite PENDING ADMIN", resp)
	}
}

func TestRevokeInviteDisablesUserAndEndsSessions(t *testing.T) {
	env := newTestEnv(t)
	invite := env.inviteRow(t, "friend@gmail.com", roleenum.USER, invitestatusenum.ACCEPTED)
	friend := env.user(t, "friend@gmail.com", roleenum.USER)
	s1 := env.session(t, friend.ID)
	s2 := env.session(t, friend.ID)
	adminSession := env.session(t, env.admin.ID)

	resp, err := env.svc.RevokeInvite(context.Background(), env.admin.ID, invite.ID)
	if err != nil {
		t.Fatal(err)
	}

	if resp.Status != invitestatusenum.REVOKED || resp.RevokedBy == nil || *resp.RevokedBy != env.admin.ID {
		t.Errorf("invite = %+v", resp)
	}

	if env.store.Users[friend.ID].Status != userstatusenum.DISABLED {
		t.Error("friend should be DISABLED")
	}

	for _, id := range []string{s1.ID, s2.ID} {
		if env.store.Sessions[id].RevokedAt == nil {
			t.Errorf("session %s should be revoked", id)
		}
	}

	if env.store.Sessions[adminSession.ID].RevokedAt != nil {
		t.Error("admin session must not be touched")
	}

	again, err := env.svc.RevokeInvite(context.Background(), env.admin.ID, invite.ID)
	if err != nil || again.Status != invitestatusenum.REVOKED {
		t.Errorf("revoking twice should be a no-op, got %+v %+v", again, err)
	}
}

func TestRevokeInviteRules(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.svc.RevokeInvite(context.Background(), env.admin.ID, "missing")
	wantCode(t, err, httperror.NOT_FOUND, MsgInviteNotFound)

	own, _ := env.store.Repository().InviteRepository.GetByEmail(context.Background(), "admin@gmail.com", nil)
	_, err = env.svc.RevokeInvite(context.Background(), env.admin.ID, own.ID)
	wantCode(t, err, httperror.CONFLICT, MsgRevokeOwnInvite)
}

func TestListInvitesFilter(t *testing.T) {
	env := newTestEnv(t)
	env.inviteRow(t, "p@gmail.com", roleenum.USER, invitestatusenum.PENDING)
	env.inviteRow(t, "r@gmail.com", roleenum.USER, invitestatusenum.REVOKED)

	all, _ := env.svc.ListInvites(context.Background(), ListInvitesRequest{})
	pending, _ := env.svc.ListInvites(context.Background(), ListInvitesRequest{Status: "PENDING"})

	if len(all) != 3 || len(pending) != 1 || pending[0].Email != "p@gmail.com" {
		t.Errorf("all=%d pending=%+v", len(all), pending)
	}
}

func TestLastAdminProtection(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, err := env.svc.UpdateUserRole(ctx, env.admin.ID, env.admin.ID, UpdateUserRoleRequest{Role: roleenum.USER})
	wantCode(t, err, httperror.CONFLICT, MsgLastAdmin)

	second := env.user(t, "second@gmail.com", roleenum.USER)
	if _, err := env.svc.UpdateUserRole(ctx, env.admin.ID, second.ID, UpdateUserRoleRequest{Role: roleenum.ADMIN}); err != nil {
		t.Fatal(err)
	}

	resp, err := env.svc.UpdateUserRole(ctx, env.admin.ID, env.admin.ID, UpdateUserRoleRequest{Role: roleenum.USER})
	if err != nil || resp.Role != roleenum.USER {
		t.Fatalf("demote with two admins = %+v, %+v", resp, err)
	}

	_, err = env.svc.UpdateUserStatus(ctx, second.ID, env.admin.ID, UpdateUserStatusRequest{Status: userstatusenum.DISABLED})
	if err != nil {
		t.Fatalf("disabling a plain user: %+v", err)
	}

	_, err = env.svc.UpdateUserRole(ctx, second.ID, second.ID, UpdateUserRoleRequest{Role: roleenum.USER})
	wantCode(t, err, httperror.CONFLICT, MsgLastAdmin)
}

func TestUpdateUserStatus(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	friend := env.user(t, "friend@gmail.com", roleenum.USER)
	s := env.session(t, friend.ID)

	_, err := env.svc.UpdateUserStatus(ctx, env.admin.ID, env.admin.ID, UpdateUserStatusRequest{Status: userstatusenum.DISABLED})
	wantCode(t, err, httperror.CONFLICT, MsgDisableOwnAccount)

	resp, err := env.svc.UpdateUserStatus(ctx, env.admin.ID, friend.ID, UpdateUserStatusRequest{Status: userstatusenum.DISABLED})
	if err != nil || resp.Status != userstatusenum.DISABLED {
		t.Fatalf("disable = %+v, %+v", resp, err)
	}

	if env.store.Sessions[s.ID].RevokedAt == nil {
		t.Error("disabling must revoke sessions")
	}

	resp, err = env.svc.UpdateUserStatus(ctx, env.admin.ID, friend.ID, UpdateUserStatusRequest{Status: userstatusenum.ACTIVE})
	if err != nil || resp.Status != userstatusenum.ACTIVE {
		t.Fatalf("enable = %+v, %+v", resp, err)
	}

	_, err = env.svc.UpdateUserStatus(ctx, env.admin.ID, "missing", UpdateUserStatusRequest{Status: userstatusenum.ACTIVE})
	wantCode(t, err, httperror.NOT_FOUND, MsgUserNotFound)
}

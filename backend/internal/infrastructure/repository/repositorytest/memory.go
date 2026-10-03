// Package repositorytest provides in-memory repositories for service unit tests.
// It mirrors the real repositories' behaviour closely enough for business logic
// tests; database details (indexes, constraints) are covered by integration tests.
package repositorytest

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// Store holds all in-memory tables. Build repositories with the methods below.
type Store struct {
	mu       sync.Mutex
	Users    map[string]entity.User
	Invites  map[string]entity.Invite
	Sessions map[string]entity.Session
}

func NewStore() *Store {
	return &Store{
		Users:    map[string]entity.User{},
		Invites:  map[string]entity.Invite{},
		Sessions: map[string]entity.Session{},
	}
}

func (s *Store) Repository() repository.Repository {
	return repository.Repository{
		Transactor:        Transactor{},
		UserRepository:    &UserRepository{s: s},
		InviteRepository:  &InviteRepository{s: s},
		SessionRepository: &SessionRepository{s: s},
	}
}

func stamp(base *entity.BaseModel) {
	now := time.Now()
	if base.ID == "" {
		base.ID = entity.NewID()
		base.CreatedAt = now
	}
	base.UpdatedAt = now
}

// Transactor runs fn directly; the in-memory store has no rollback.
type Transactor struct{}

func (Transactor) WithTransaction(_ context.Context, fn func(tx *gorm.DB) httperror.AppError) httperror.AppError {
	return fn(nil)
}

type UserRepository struct{ s *Store }

func (r *UserRepository) Save(_ context.Context, user entity.User, _ *gorm.DB) (entity.User, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	stamp(&user.BaseModel)
	r.s.Users[user.ID] = user

	return user, nil
}

func (r *UserRepository) GetById(_ context.Context, id string, _ *gorm.DB) (*entity.User, httperror.AppError) {
	return r.find(func(u entity.User) bool { return u.ID == id }), nil
}

func (r *UserRepository) GetByEmail(_ context.Context, email string, _ *gorm.DB) (*entity.User, httperror.AppError) {
	return r.find(func(u entity.User) bool { return strings.EqualFold(u.Email, email) }), nil
}

func (r *UserRepository) GetByGoogleSub(_ context.Context, googleSub string, _ *gorm.DB) (*entity.User, httperror.AppError) {
	return r.find(func(u entity.User) bool { return u.GoogleSub != nil && *u.GoogleSub == googleSub }), nil
}

func (r *UserRepository) GetAll(_ context.Context, _ *gorm.DB) ([]entity.User, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	users := make([]entity.User, 0, len(r.s.Users))
	for _, u := range r.s.Users {
		users = append(users, u)
	}
	sort.Slice(users, func(i, j int) bool { return users[i].CreatedAt.Before(users[j].CreatedAt) })

	return users, nil
}

func (r *UserRepository) CountActiveAdmins(_ context.Context, _ *gorm.DB) (int64, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	var count int64
	for _, u := range r.s.Users {
		if u.Role == roleenum.ADMIN && u.Status == userstatusenum.ACTIVE {
			count++
		}
	}

	return count, nil
}

func (r *UserRepository) LockById(_ context.Context, _ string, _ *gorm.DB) httperror.AppError {
	return nil
}

func (r *UserRepository) find(match func(entity.User) bool) *entity.User {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	for _, u := range r.s.Users {
		if match(u) {
			found := u
			return &found
		}
	}

	return nil
}

type InviteRepository struct{ s *Store }

func (r *InviteRepository) Save(_ context.Context, invite entity.Invite, _ *gorm.DB) (entity.Invite, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	stamp(&invite.BaseModel)
	r.s.Invites[invite.ID] = invite

	return invite, nil
}

func (r *InviteRepository) GetById(_ context.Context, id string, _ *gorm.DB) (*entity.Invite, httperror.AppError) {
	return r.find(func(i entity.Invite) bool { return i.ID == id }), nil
}

func (r *InviteRepository) GetByEmail(_ context.Context, email string, _ *gorm.DB) (*entity.Invite, httperror.AppError) {
	return r.find(func(i entity.Invite) bool { return strings.EqualFold(i.Email, email) }), nil
}

func (r *InviteRepository) GetAll(
	_ context.Context, status *invitestatusenum.InviteStatus, _ *gorm.DB,
) ([]entity.Invite, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	invites := []entity.Invite{}
	for _, i := range r.s.Invites {
		if status == nil || i.Status == *status {
			invites = append(invites, i)
		}
	}
	sort.Slice(invites, func(a, b int) bool { return invites[a].CreatedAt.After(invites[b].CreatedAt) })

	return invites, nil
}

func (r *InviteRepository) find(match func(entity.Invite) bool) *entity.Invite {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	for _, i := range r.s.Invites {
		if match(i) {
			found := i
			return &found
		}
	}

	return nil
}

type SessionRepository struct{ s *Store }

func (r *SessionRepository) Save(_ context.Context, session entity.Session, _ *gorm.DB) (entity.Session, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	stamp(&session.BaseModel)
	session.User = nil
	r.s.Sessions[session.ID] = session

	return session, nil
}

func (r *SessionRepository) GetActiveByTokenHash(
	_ context.Context, tokenHash string, now time.Time, _ *gorm.DB,
) (*entity.Session, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	for _, session := range r.s.Sessions {
		if session.TokenHash != tokenHash || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
			continue
		}

		found := session
		if user, ok := r.s.Users[session.UserId]; ok {
			found.User = &user
		}

		return &found, nil
	}

	return nil, nil
}

func (r *SessionRepository) UpdateLastSeen(_ context.Context, id string, now time.Time, _ *gorm.DB) httperror.AppError {
	r.update(func(s *entity.Session) bool { return s.ID == id }, func(s *entity.Session) { s.LastSeenAt = now })
	return nil
}

func (r *SessionRepository) Revoke(_ context.Context, id string, now time.Time, _ *gorm.DB) httperror.AppError {
	r.update(func(s *entity.Session) bool { return s.ID == id && s.RevokedAt == nil },
		func(s *entity.Session) { s.RevokedAt = &now })
	return nil
}

func (r *SessionRepository) RevokeAllByUserId(_ context.Context, userId string, now time.Time, _ *gorm.DB) httperror.AppError {
	r.update(func(s *entity.Session) bool { return s.UserId == userId && s.RevokedAt == nil },
		func(s *entity.Session) { s.RevokedAt = &now })
	return nil
}

func (r *SessionRepository) DeleteEndedBefore(_ context.Context, before time.Time, _ *gorm.DB) (int64, httperror.AppError) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	var deleted int64
	for id, session := range r.s.Sessions {
		if session.ExpiresAt.Before(before) || (session.RevokedAt != nil && session.RevokedAt.Before(before)) {
			delete(r.s.Sessions, id)
			deleted++
		}
	}

	return deleted, nil
}

func (r *SessionRepository) update(match func(*entity.Session) bool, apply func(*entity.Session)) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	for id, session := range r.s.Sessions {
		if match(&session) {
			apply(&session)
			r.s.Sessions[id] = session
		}
	}
}

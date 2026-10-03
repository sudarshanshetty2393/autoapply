package admin

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type AdminService interface {
	CreateInvite(ctx context.Context, adminId string, req CreateInviteRequest) (InviteResponse, httperror.AppError)
	ListInvites(ctx context.Context, req ListInvitesRequest) ([]InviteResponse, httperror.AppError)
	RevokeInvite(ctx context.Context, adminId string, inviteId string) (InviteResponse, httperror.AppError)
	ListUsers(ctx context.Context) ([]UserResponse, httperror.AppError)
	UpdateUserRole(ctx context.Context, adminId string, userId string, req UpdateUserRoleRequest) (UserResponse, httperror.AppError)
	UpdateUserStatus(ctx context.Context, adminId string, userId string, req UpdateUserStatusRequest) (UserResponse, httperror.AppError)
}

type adminService struct {
	userRepo    repository.UserRepository
	inviteRepo  repository.InviteRepository
	sessionRepo repository.SessionRepository
	transactor  repository.Transactor
	now         func() time.Time
}

func NewAdminService(
	userRepo repository.UserRepository,
	inviteRepo repository.InviteRepository,
	sessionRepo repository.SessionRepository,
	transactor repository.Transactor,
) AdminService {
	return &adminService{
		userRepo:    userRepo,
		inviteRepo:  inviteRepo,
		sessionRepo: sessionRepo,
		transactor:  transactor,
		now:         time.Now,
	}
}

// CreateInvite adds a PENDING invite, or re-activates a revoked one with the new role.
func (s *adminService) CreateInvite(ctx context.Context, adminId string, req CreateInviteRequest) (InviteResponse, httperror.AppError) {
	log := logger.GetLogger()
	email := common.NormalizeEmail(req.Email)

	var result entity.Invite

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		existing, err := s.inviteRepo.GetByEmail(ctx, email, tx)
		if err != nil {
			return err
		}

		invite := entity.Invite{}
		if existing != nil {
			if existing.Status != invitestatusenum.REVOKED {
				return httperror.NewHTTPError(httperror.CONFLICT, MsgAlreadyInvited)
			}
			invite = *existing
		}

		invite.Email = email
		invite.Role = req.Role
		invite.Status = invitestatusenum.PENDING
		invite.InvitedBy = &adminId
		invite.AcceptedAt = nil
		invite.RevokedAt = nil
		invite.RevokedBy = nil

		result, err = s.inviteRepo.Save(ctx, invite, tx)

		return err
	})
	if err != nil {
		return InviteResponse{}, err
	}

	log.InfoCtx(ctx, "admin %s invited %s as %s", adminId, email, req.Role)

	return toInviteResponse(result), nil
}

func (s *adminService) ListInvites(ctx context.Context, req ListInvitesRequest) ([]InviteResponse, httperror.AppError) {
	var status *invitestatusenum.InviteStatus
	if req.Status != "" {
		parsed := invitestatusenum.InviteStatusEnumMap[req.Status]
		status = &parsed
	}

	invites, err := s.inviteRepo.GetAll(ctx, status, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]InviteResponse, 0, len(invites))
	for _, invite := range invites {
		resp = append(resp, toInviteResponse(invite))
	}

	return resp, nil
}

// RevokeInvite revokes the invite and, if the person already has an account,
// disables it and ends all their sessions. Their data is kept.
func (s *adminService) RevokeInvite(ctx context.Context, adminId string, inviteId string) (InviteResponse, httperror.AppError) {
	log := logger.GetLogger()
	now := s.now()

	var result entity.Invite

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		invite, err := s.inviteRepo.GetById(ctx, inviteId, tx)
		if err != nil {
			return err
		}
		if invite == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgInviteNotFound)
		}

		if invite.Status == invitestatusenum.REVOKED {
			result = *invite
			return nil
		}

		if err := s.ensureNotSelf(ctx, adminId, invite.Email, tx); err != nil {
			return err
		}

		user, err := s.userRepo.GetByEmail(ctx, invite.Email, tx)
		if err != nil {
			return err
		}

		if user != nil {
			if err := s.disableUser(ctx, *user, now, tx); err != nil {
				return err
			}
		}

		invite.Status = invitestatusenum.REVOKED
		invite.RevokedAt = &now
		invite.RevokedBy = &adminId

		result, err = s.inviteRepo.Save(ctx, *invite, tx)

		return err
	})
	if err != nil {
		return InviteResponse{}, err
	}

	log.InfoCtx(ctx, "admin %s revoked invite %s for %s", adminId, inviteId, result.Email)

	return toInviteResponse(result), nil
}

func (s *adminService) ListUsers(ctx context.Context) ([]UserResponse, httperror.AppError) {
	users, err := s.userRepo.GetAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]UserResponse, 0, len(users))
	for _, user := range users {
		resp = append(resp, toUserResponse(user))
	}

	return resp, nil
}

// UpdateUserRole promotes or demotes a user; the last active admin cannot be demoted.
func (s *adminService) UpdateUserRole(
	ctx context.Context, adminId string, userId string, req UpdateUserRoleRequest,
) (UserResponse, httperror.AppError) {
	log := logger.GetLogger()

	var result entity.User

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		user, err := s.getUser(ctx, userId, tx)
		if err != nil {
			return err
		}

		if user.Role == req.Role {
			result = user
			return nil
		}

		if user.Role == roleenum.ADMIN {
			if err := s.ensureNotLastAdmin(ctx, user, tx); err != nil {
				return err
			}
		}

		user.Role = req.Role
		result, err = s.userRepo.Save(ctx, user, tx)

		return err
	})
	if err != nil {
		return UserResponse{}, err
	}

	log.InfoCtx(ctx, "admin %s set role of user %s to %s", adminId, userId, req.Role)

	return toUserResponse(result), nil
}

// UpdateUserStatus disables (ending all sessions) or re-enables a user.
func (s *adminService) UpdateUserStatus(
	ctx context.Context, adminId string, userId string, req UpdateUserStatusRequest,
) (UserResponse, httperror.AppError) {
	log := logger.GetLogger()
	now := s.now()

	var result entity.User

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		user, err := s.getUser(ctx, userId, tx)
		if err != nil {
			return err
		}

		if req.Status == userstatusenum.DISABLED {
			if userId == adminId {
				return httperror.NewHTTPError(httperror.CONFLICT, MsgDisableOwnAccount)
			}
			if err := s.disableUser(ctx, user, now, tx); err != nil {
				return err
			}
			user.Status = userstatusenum.DISABLED
			result = user

			return nil
		}

		user.Status = userstatusenum.ACTIVE
		result, err = s.userRepo.Save(ctx, user, tx)

		return err
	})
	if err != nil {
		return UserResponse{}, err
	}

	log.InfoCtx(ctx, "admin %s set status of user %s to %s", adminId, userId, req.Status)

	return toUserResponse(result), nil
}

func (s *adminService) getUser(ctx context.Context, userId string, tx *gorm.DB) (entity.User, httperror.AppError) {
	user, err := s.userRepo.GetById(ctx, userId, tx)
	if err != nil {
		return entity.User{}, err
	}

	if user == nil {
		return entity.User{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgUserNotFound)
	}

	return *user, nil
}

// disableUser marks the user DISABLED and revokes all of their sessions.
func (s *adminService) disableUser(ctx context.Context, user entity.User, now time.Time, tx *gorm.DB) httperror.AppError {
	if err := s.ensureNotLastAdmin(ctx, user, tx); err != nil {
		return err
	}

	user.Status = userstatusenum.DISABLED
	if _, err := s.userRepo.Save(ctx, user, tx); err != nil {
		return err
	}

	return s.sessionRepo.RevokeAllByUserId(ctx, user.ID, now, tx)
}

func (s *adminService) ensureNotLastAdmin(ctx context.Context, user entity.User, tx *gorm.DB) httperror.AppError {
	if user.Role != roleenum.ADMIN || user.Status != userstatusenum.ACTIVE {
		return nil
	}

	count, err := s.userRepo.CountActiveAdmins(ctx, tx)
	if err != nil {
		return err
	}

	if count <= 1 {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgLastAdmin)
	}

	return nil
}

func (s *adminService) ensureNotSelf(ctx context.Context, adminId string, email string, tx *gorm.DB) httperror.AppError {
	admin, err := s.userRepo.GetById(ctx, adminId, tx)
	if err != nil {
		return err
	}

	if admin != nil && strings.EqualFold(admin.Email, email) {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgRevokeOwnInvite)
	}

	return nil
}

func toInviteResponse(invite entity.Invite) InviteResponse {
	return InviteResponse{
		Id:         invite.ID,
		Email:      invite.Email,
		Role:       invite.Role,
		Status:     invite.Status,
		InvitedBy:  invite.InvitedBy,
		AcceptedAt: invite.AcceptedAt,
		RevokedAt:  invite.RevokedAt,
		RevokedBy:  invite.RevokedBy,
		CreatedAt:  invite.CreatedAt,
	}
}

func toUserResponse(user entity.User) UserResponse {
	return UserResponse{
		Id:          user.ID,
		Email:       user.Email,
		Name:        user.Name,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}
}

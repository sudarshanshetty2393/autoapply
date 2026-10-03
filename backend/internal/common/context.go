package common

import (
	"context"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type ctxKey string

const (
	UserIdCtxKey    ctxKey = "userId"
	RoleCtxKey      ctxKey = "role"
	SessionIdCtxKey ctxKey = "sessionId"
)

// SetAuthInCtx stores the authenticated caller; only the auth middleware calls it.
func SetAuthInCtx(ctx context.Context, userId string, role roleenum.Role, sessionId string) context.Context {
	ctx = context.WithValue(ctx, UserIdCtxKey, userId)
	ctx = context.WithValue(ctx, RoleCtxKey, role)
	ctx = context.WithValue(ctx, SessionIdCtxKey, sessionId)

	return ctx
}

// ExtractUserIdFromCtx returns the logged-in user's id. Services must use this,
// never a user id sent by the client.
func ExtractUserIdFromCtx(ctx context.Context) (string, httperror.AppError) {
	userId, ok := ctx.Value(UserIdCtxKey).(string)
	if !ok || userId == "" {
		return "", httperror.NewHTTPError(httperror.UNAUTHORIZED, "login required")
	}

	return userId, nil
}

func ExtractRoleFromCtx(ctx context.Context) (roleenum.Role, httperror.AppError) {
	role, ok := ctx.Value(RoleCtxKey).(roleenum.Role)
	if !ok || role == "" {
		return "", httperror.NewHTTPError(httperror.UNAUTHORIZED, "login required")
	}

	return role, nil
}

func ExtractSessionIdFromCtx(ctx context.Context) (string, httperror.AppError) {
	sessionId, ok := ctx.Value(SessionIdCtxKey).(string)
	if !ok || sessionId == "" {
		return "", httperror.NewHTTPError(httperror.UNAUTHORIZED, "login required")
	}

	return sessionId, nil
}

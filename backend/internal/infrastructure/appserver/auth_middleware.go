package appserver

import (
	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// AuthMiddleware resolves the aa_session cookie to the logged-in user and puts
// userId, role and sessionId into the request context. No valid session: 401.
func AuthMiddleware(authService auth.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, _ := c.Cookie(auth.SessionCookieName)

		authUser, err := authService.Authenticate(c.Request.Context(), sessionToken)
		if err != nil {
			abortWithError(c, err)
			return
		}

		ctx := common.SetAuthInCtx(c.Request.Context(), authUser.UserId, authUser.Role, authUser.SessionId)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// RequireRole allows the request only when the caller has the given role. Use after AuthMiddleware.
func RequireRole(role roleenum.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		callerRole, err := common.ExtractRoleFromCtx(c.Request.Context())
		if err != nil {
			abortWithError(c, err)
			return
		}

		if callerRole != role {
			abortWithError(c, httperror.NewHTTPError(httperror.FORBIDDEN, admin.MsgAdminAccessDenied))
			return
		}

		c.Next()
	}
}

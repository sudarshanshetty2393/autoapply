package appserver

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

func LoadRoutes(r *gin.Engine, s internal.Services) {
	// Swagger documentation route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	registerHealthCheckRoutes(r, s.HealthService)

	api := r.Group("/api")
	v1 := api.Group("/v1")

	authMiddleware := AuthMiddleware(s.AuthService)

	registerAuthRoutes(v1, s.AuthService, s.AuthSettings, authMiddleware)

	adminGroup := v1.Group("/admin", authMiddleware, RequireRole(roleenum.ADMIN))
	registerAdminRoutes(adminGroup, s.AdminService)
}

func registerHealthCheckRoutes(r *gin.Engine, s health.HealthService) {
	ctrl := health.NewHealthController(s)

	r.GET("/health", wrapHandler(ctrl.GetHealth))
}

func registerAuthRoutes(v1 *gin.RouterGroup, s auth.AuthService, settings auth.Settings, authMiddleware gin.HandlerFunc) {
	ctrl := auth.NewAuthController(s, settings)
	authGroup := v1.Group("/auth")

	authGroup.GET("/login", wrapHandler(ctrl.Login))
	authGroup.GET("/callback", wrapHandler(ctrl.Callback))
	authGroup.POST("/logout", authMiddleware, wrapHandler(ctrl.Logout))
	authGroup.GET("/me", authMiddleware, wrapHandler(ctrl.GetMe))

	// local-only shortcut; the route does not exist unless ENV=local and AUTH_DEVLOGIN=true
	if settings.DevLoginEnabled {
		authGroup.POST("/dev-login", wrapHandler(ctrl.DevLogin))
	}
}

func registerAdminRoutes(adminGroup *gin.RouterGroup, s admin.AdminService) {
	ctrl := admin.NewAdminController(s)

	adminGroup.POST("/invites", wrapHandler(ctrl.CreateInvite))
	adminGroup.GET("/invites", wrapHandler(ctrl.ListInvites))
	adminGroup.DELETE("/invites/:id", wrapHandler(ctrl.RevokeInvite))
	adminGroup.GET("/users", wrapHandler(ctrl.ListUsers))
	adminGroup.PATCH("/users/:id/role", wrapHandler(ctrl.UpdateUserRole))
	adminGroup.PATCH("/users/:id/status", wrapHandler(ctrl.UpdateUserStatus))
}

func wrapHandler(f func(c *gin.Context) httperror.AppError) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := f(c)
		if err != nil {
			abortWithError(c, err)
			return
		}
	}
}

func abortWithError(c *gin.Context, err httperror.AppError) {
	c.AbortWithStatusJSON(err.Code, gin.H{"code": err.Code, "message": err.Message, "errorCode": httperror.GetErrorCode(err.Code)})
}

package appserver

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

func LoadRoutes(r *gin.Engine, s internal.Services) {
	// Swagger documentation route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	registerHealthCheckRoutes(r, s.HealthService)
}

func registerHealthCheckRoutes(r *gin.Engine, s health.HealthService) {
	ctrl := health.NewHealthController(s)

	r.GET("/health", wrapHandler(ctrl.GetHealth))
}

func wrapHandler(f func(c *gin.Context) httperror.AppError) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := f(c)
		if err != nil {
			c.JSON(err.Code, gin.H{"code": err.Code, "message": err.Message, "errorCode": httperror.GetErrorCode(err.Code)})
			return
		}
	}
}

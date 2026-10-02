package health

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type HealthController struct {
	healthService HealthService
}

func NewHealthController(healthService HealthService) *HealthController {
	return &HealthController{
		healthService: healthService,
	}
}

// @Summary Health check
// @Description Reports whether the API is up and the database is reachable.
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse "Service and database are up"
// @Failure 503 {object} map[string]interface{} "Database is unreachable"
// @Router /health [get]
func (hc *HealthController) GetHealth(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	resp, err := hc.healthService.CheckHealth(ctx)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

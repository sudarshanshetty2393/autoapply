package dashboard

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type DashboardController struct {
	dashboardService DashboardService
}

func NewDashboardController(dashboardService DashboardService) *DashboardController {
	return &DashboardController{dashboardService: dashboardService}
}

// @Summary Dashboard
// @Description Master switch, today's numbers, what's waiting for you, applications per day and recent activity.
// @Tags Dashboard
// @Produce json
// @Success 200 {object} DashboardResponse "Dashboard"
// @Router /api/v1/dashboard [get]
func (dc *DashboardController) Get(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.dashboardService.Get(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

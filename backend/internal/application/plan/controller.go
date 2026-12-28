package plan

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type PlanController struct {
	planService PlanService
}

func NewPlanController(planService PlanService) *PlanController {
	return &PlanController{planService: planService}
}

// @Summary My plan
// @Description The user's plan, what it gives of each feature, what is used, and what the next plan would give.
// @Tags Plans
// @Produce json
// @Success 200 {object} PlanResponse "Plan"
// @Router /api/v1/plan [get]
func (pc *PlanController) Get(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := pc.planService.Get(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Every user's plan (admin)
// @Tags Admin
// @Produce json
// @Success 200 {array} UserPlanResponse "Plans"
// @Router /api/v1/admin/plans [get]
func (pc *PlanController) List(c *gin.Context) httperror.AppError {
	resp, err := pc.planService.List(c.Request.Context())
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Give a user a plan (admin)
// @Description From now, for some days. An empty plan ends the one they have.
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "User id"
// @Param request body SetPlanRequest true "Plan and days"
// @Success 200 {object} UserPlanResponse "Plan"
// @Router /api/v1/admin/users/{id}/plan [post]
func (pc *PlanController) Set(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	adminId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	var req SetPlanRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := pc.planService.Set(ctx, adminId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

package control

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type ControlController struct {
	controlService ControlService
}

func NewControlController(controlService ControlService) *ControlController {
	return &ControlController{
		controlService: controlService,
	}
}

// @Summary Get master controls
// @Description Switch state, dry run, limits, active hours, today's usage and whether applying can run now (with the reason).
// @Tags Controls
// @Produce json
// @Success 200 {object} ControlsResponse "Controls"
// @Router /api/v1/controls [get]
func (cc *ControlController) GetControls(c *gin.Context) httperror.AppError {
	return cc.respond(c, func(userId string) (ControlsResponse, httperror.AppError) {
		return cc.controlService.GetControls(c.Request.Context(), userId)
	})
}

// @Summary Update control settings
// @Description Dry run, limits (capped by CONTROLS_MAX* env), active hours, time zone, auto-stop. Send only what changes.
// @Tags Controls
// @Accept json
// @Produce json
// @Param request body UpdateControlsRequest true "Changes"
// @Success 200 {object} ControlsResponse "Controls"
// @Failure 400 {object} map[string]interface{} "Invalid settings"
// @Router /api/v1/controls [post]
func (cc *ControlController) UpdateControls(c *gin.Context) httperror.AppError {
	var req UpdateControlsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return cc.respond(c, func(userId string) (ControlsResponse, httperror.AppError) {
		return cc.controlService.UpdateControls(c.Request.Context(), userId, req)
	})
}

// @Summary Start applying
// @Description Needs a confirmed active resume with confirmed skills, and name/email/phone in the profile.
// @Tags Controls
// @Produce json
// @Success 200 {object} ControlsResponse "Controls"
// @Failure 409 {object} map[string]interface{} "Setup incomplete"
// @Router /api/v1/controls/start [post]
func (cc *ControlController) Start(c *gin.Context) httperror.AppError {
	return cc.respond(c, func(userId string) (ControlsResponse, httperror.AppError) {
		return cc.controlService.Start(c.Request.Context(), userId)
	})
}

// @Summary Pause applying
// @Description Keeps the queue. Optional until (YYYY-MM-DD or RFC 3339) resumes automatically.
// @Tags Controls
// @Accept json
// @Produce json
// @Param request body PauseRequest false "Pause until"
// @Success 200 {object} ControlsResponse "Controls"
// @Router /api/v1/controls/pause [post]
func (cc *ControlController) Pause(c *gin.Context) httperror.AppError {
	var req PauseRequest
	if c.Request.ContentLength > 0 {
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
		}
	}

	return cc.respond(c, func(userId string) (ControlsResponse, httperror.AppError) {
		return cc.controlService.Pause(c.Request.Context(), userId, req)
	})
}

// @Summary Stop applying
// @Description Stops and cancels every queued application.
// @Tags Controls
// @Produce json
// @Success 200 {object} ControlsResponse "Controls"
// @Router /api/v1/controls/stop [post]
func (cc *ControlController) Stop(c *gin.Context) httperror.AppError {
	return cc.respond(c, func(userId string) (ControlsResponse, httperror.AppError) {
		return cc.controlService.Stop(c.Request.Context(), userId)
	})
}

func (cc *ControlController) respond(c *gin.Context, call func(userId string) (ControlsResponse, httperror.AppError)) httperror.AppError {
	userId, err := common.ExtractUserIdFromCtx(c.Request.Context())
	if err != nil {
		return err
	}

	resp, err := call(userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

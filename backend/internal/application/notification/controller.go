package notification

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type NotificationController struct {
	notificationService NotificationService
}

func NewNotificationController(notificationService NotificationService) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

// @Summary Get alert settings
// @Description Telegram link state and which alerts you get.
// @Tags Notifications
// @Produce json
// @Success 200 {object} SettingsResponse "Settings"
// @Router /api/v1/notifications/settings [get]
func (nc *NotificationController) GetSettings(c *gin.Context) httperror.AppError {
	return nc.respond(c, func(userId string) (any, httperror.AppError) {
		return nc.notificationService.GetSettings(c.Request.Context(), userId)
	})
}

// @Summary Update alert settings
// @Description Send only what changes. summaryHour is your local hour (0-23) for the daily summary.
// @Tags Notifications
// @Accept json
// @Produce json
// @Param request body UpdateSettingsRequest true "Settings"
// @Success 200 {object} SettingsResponse "Settings"
// @Router /api/v1/notifications/settings [post]
func (nc *NotificationController) UpdateSettings(c *gin.Context) httperror.AppError {
	var req UpdateSettingsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return nc.respond(c, func(userId string) (any, httperror.AppError) {
		return nc.notificationService.UpdateSettings(c.Request.Context(), userId, req)
	})
}

// @Summary Start linking Telegram
// @Description Returns a one-time t.me link; open it and press Start in Telegram to connect the chat.
// @Tags Notifications
// @Produce json
// @Success 200 {object} LinkResponse "Link"
// @Failure 503 {object} map[string]interface{} "Telegram not set up"
// @Router /api/v1/notifications/telegram/link [post]
func (nc *NotificationController) StartTelegramLink(c *gin.Context) httperror.AppError {
	return nc.respond(c, func(userId string) (any, httperror.AppError) {
		return nc.notificationService.StartTelegramLink(c.Request.Context(), userId)
	})
}

// @Summary Unlink Telegram
// @Tags Notifications
// @Produce json
// @Success 200 {object} SettingsResponse "Settings"
// @Router /api/v1/notifications/telegram/link [delete]
func (nc *NotificationController) UnlinkTelegram(c *gin.Context) httperror.AppError {
	return nc.respond(c, func(userId string) (any, httperror.AppError) {
		return nc.notificationService.UnlinkTelegram(c.Request.Context(), userId)
	})
}

// @Summary Send a test alert
// @Tags Notifications
// @Produce json
// @Success 200 {object} MessageResponse "Queued"
// @Failure 409 {object} map[string]interface{} "Not linked"
// @Router /api/v1/notifications/telegram/test [post]
func (nc *NotificationController) SendTest(c *gin.Context) httperror.AppError {
	return nc.respond(c, func(userId string) (any, httperror.AppError) {
		return nc.notificationService.SendTest(c.Request.Context(), userId)
	})
}

func (nc *NotificationController) respond(c *gin.Context, call func(userId string) (any, httperror.AppError)) httperror.AppError {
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

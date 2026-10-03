package onboarding

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type OnboardingController struct {
	onboardingService OnboardingService
}

func NewOnboardingController(onboardingService OnboardingService) *OnboardingController {
	return &OnboardingController{onboardingService: onboardingService}
}

// @Summary Setup progress
// @Description Which first-run steps are done: profile basics, a usable resume, a search profile, Telegram (optional).
// @Tags Onboarding
// @Produce json
// @Success 200 {object} StatusResponse "Progress"
// @Router /api/v1/onboarding [get]
func (oc *OnboardingController) GetStatus(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := oc.onboardingService.GetStatus(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

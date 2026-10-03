package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type ProfileController struct {
	profileService ProfileService
}

func NewProfileController(profileService ProfileService) *ProfileController {
	return &ProfileController{
		profileService: profileService,
	}
}

// @Summary Get profile
// @Description Your profile. Before the first save every section is empty, with EEO fields set to PREFER_NOT_TO_SAY.
// @Tags Profile
// @Produce json
// @Success 200 {object} ProfileResponse "Profile"
// @Failure 401 {object} map[string]interface{} "Login required"
// @Router /api/v1/profile [get]
func (pc *ProfileController) GetProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := pc.profileService.GetProfile(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Save profile
// @Description Saves the sections you send; sections left out stay as they were. Inside a sent section every field is replaced.
// @Tags Profile
// @Accept json
// @Produce json
// @Param request body ProfileRequest true "Profile sections"
// @Success 200 {object} ProfileResponse "Saved profile"
// @Failure 400 {object} map[string]interface{} "Invalid fields"
// @Router /api/v1/profile [post]
func (pc *ProfileController) SaveProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req ProfileRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := pc.profileService.SaveProfile(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

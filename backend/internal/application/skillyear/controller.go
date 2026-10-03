package skillyear

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type SkillYearController struct {
	skillYearService SkillYearService
}

func NewSkillYearController(skillYearService SkillYearService) *SkillYearController {
	return &SkillYearController{
		skillYearService: skillYearService,
	}
}

// @Summary List skill years
// @Description Years of experience per skill, most first.
// @Tags Skill years
// @Produce json
// @Success 200 {array} SkillYearItem "Skill years"
// @Router /api/v1/skill-years [get]
func (sc *SkillYearController) ListSkillYears(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := sc.skillYearService.ListSkillYears(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Replace skill years
// @Description Replaces the whole list in one call. Skill names are normalized with the skills dictionary.
// @Tags Skill years
// @Accept json
// @Produce json
// @Param request body SaveSkillYearsRequest true "Full list"
// @Success 200 {array} SkillYearItem "Saved list"
// @Failure 400 {object} map[string]interface{} "Invalid list"
// @Router /api/v1/skill-years [post]
func (sc *SkillYearController) SaveSkillYears(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req SaveSkillYearsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := sc.skillYearService.SaveSkillYears(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

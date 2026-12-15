package tailor

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type TailorController struct {
	tailorService TailorService
}

func NewTailorController(tailorService TailorService) *TailorController {
	return &TailorController{tailorService: tailorService}
}

// @Summary Get a match's tailored resume
// @Description What changed, the job's must-have skills named before and after, the real gaps, and the page drawn
// @Description with the given template (default: the one chosen).
// @Tags Tailoring
// @Produce json
// @Param id path string true "Match id"
// @Param template query string false "CLASSIC or MODERN"
// @Success 200 {object} TailoredResponse "Tailored resume (state \"\" when there is none)"
// @Router /api/v1/jobs/matched/{id}/tailored [get]
func (tc *TailorController) Get(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := tc.tailorService.Get(ctx, userId, c.Param("id"), c.Query("template"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Tailor the resume for this job
// @Description Rewords the resume matching picked for this job (one AI call, counted against the daily limit). A fact
// @Description check keeps your own words wherever the rewrite adds a number, skill or name your resume doesn't have.
// @Description Only for matches waiting for approval; nothing is sent until you approve with it.
// @Tags Tailoring
// @Produce json
// @Param id path string true "Match id"
// @Success 200 {object} TailoredResponse "Tailored resume"
// @Failure 409 {object} map[string]interface{} "Not waiting for approval"
// @Failure 429 {object} map[string]interface{} "Today's tailorings are used"
// @Router /api/v1/jobs/matched/{id}/tailor [post]
func (tc *TailorController) Tailor(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := tc.tailorService.Tailor(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Discard a match's tailored resume
// @Tags Tailoring
// @Param id path string true "Match id"
// @Success 204 "Discarded"
// @Router /api/v1/jobs/matched/{id}/tailor/discard [post]
func (tc *TailorController) Discard(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := tc.tailorService.Discard(ctx, userId, c.Param("id")); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)

	return nil
}

// @Summary Approve the match with its tailored resume
// @Description Queues the match; its tailored resume is printed first and sent for this job only.
// @Tags Tailoring
// @Accept json
// @Param id path string true "Match id"
// @Param request body ApproveRequest false "Template"
// @Success 204 "Approved"
// @Router /api/v1/jobs/matched/{id}/tailor/approve [post]
func (tc *TailorController) Approve(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req ApproveRequest
	if c.Request.ContentLength > 0 {
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
		}
	}

	if err := tc.tailorService.Approve(ctx, userId, c.Param("id"), req); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)

	return nil
}

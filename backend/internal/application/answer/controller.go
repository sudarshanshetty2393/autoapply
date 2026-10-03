package answer

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type AnswerController struct {
	answerService AnswerService
}

func NewAnswerController(answerService AnswerService) *AnswerController {
	return &AnswerController{
		answerService: answerService,
	}
}

// @Summary List answers
// @Description Your answer bank. The first call creates 8 default questions with empty values.
// @Tags Answers
// @Produce json
// @Success 200 {array} AnswerResponse "Answers"
// @Router /api/v1/answers [get]
func (ac *AnswerController) ListAnswers(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := ac.answerService.ListAnswers(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Save an answer
// @Description Creates or updates the answer with this key. Variants hold a different text per role tag.
// @Tags Answers
// @Accept json
// @Produce json
// @Param request body SaveAnswerRequest true "Answer"
// @Success 200 {object} AnswerResponse "Saved answer"
// @Failure 400 {object} map[string]interface{} "Invalid answer"
// @Router /api/v1/answers [post]
func (ac *AnswerController) SaveAnswer(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req SaveAnswerRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := ac.answerService.SaveAnswer(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Delete an answer
// @Tags Answers
// @Produce json
// @Param key path string true "Answer key"
// @Success 200 {object} MessageResponse "Deleted"
// @Failure 404 {object} map[string]interface{} "Answer not found"
// @Router /api/v1/answers/{key} [delete]
func (ac *AnswerController) DeleteAnswer(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := ac.answerService.DeleteAnswer(ctx, userId, c.Param("key")); err != nil {
		return err
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "answer deleted"})

	return nil
}

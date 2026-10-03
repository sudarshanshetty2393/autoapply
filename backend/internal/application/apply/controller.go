package apply

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type ApplyController struct {
	applyService ApplyService
}

func NewApplyController(applyService ApplyService) *ApplyController {
	return &ApplyController{
		applyService: applyService,
	}
}

// @Summary Upcoming applications
// @Description Queued matches in apply order (tier, score, freshness), the next scheduled run and why applying may be on hold.
// @Tags Apply
// @Produce json
// @Success 200 {object} UpcomingResponse "Apply queue"
// @Router /api/v1/apply/queue [get]
func (ac *ApplyController) ListUpcoming(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.ListUpcoming(c.Request.Context(), userId)
	})
}

// @Summary Dry-run one match now
// @Description The worker fills this form now without submitting (no pacing or limits).
// @Description The result shows in the match status and the Continue-later queue.
// @Tags Apply
// @Produce json
// @Param matchId path string true "Match id"
// @Success 202 {object} DryRunResponse "Queued"
// @Failure 409 {object} map[string]interface{} "Running, applied or setup incomplete"
// @Router /api/v1/apply/dry-run/{matchId} [post]
func (ac *ApplyController) DryRun(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusAccepted, func(userId string) (any, httperror.AppError) {
		return ac.applyService.QueueDryRun(c.Request.Context(), userId, c.Param("matchId"))
	})
}

// @Summary Continue-later queue
// @Description Applications the bot had to stop (CAPTCHA, login, unanswered questions, unsupported form).
// @Description Newest first, with the open-item badge count.
// @Tags Continue-later queue
// @Produce json
// @Param status query string false "OPEN, REQUEUED, DONE, DISMISSED or EXPIRED"
// @Param reason query string false "CAPTCHA, LOGIN_REQUIRED, NEEDS_INPUT, UNSUPPORTED or INTERRUPTED"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} QueueListResponse "Items"
// @Router /api/v1/queue [get]
func (ac *ApplyController) ListQueue(c *gin.Context) httperror.AppError {
	var req ListQueueRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.ListQueue(c.Request.Context(), userId, req)
	})
}

// @Summary Get a queue item
// @Description Everything kept for finishing by hand: job, resume version, every mapped answer and the open questions.
// @Tags Continue-later queue
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} QueueItemResponse "Item"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/queue/{id} [get]
func (ac *ApplyController) GetQueueItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.GetQueueItem(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Queue item screenshot
// @Description Streams the screenshot of how far the bot got.
// @Tags Continue-later queue
// @Produce image/jpeg
// @Param id path string true "Item id"
// @Success 200 {file} file "JPEG"
// @Failure 404 {object} map[string]interface{} "No screenshot"
// @Router /api/v1/queue/{id}/screenshot [get]
func (ac *ApplyController) GetScreenshot(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := ac.applyService.GetScreenshot(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	defer func() { _ = file.Body.Close() }()

	c.DataFromReader(http.StatusOK, file.SizeBytes, file.ContentType, file.Body, map[string]string{
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	})

	return nil
}

// @Summary Mark applied by hand
// @Description You finished this application yourself; the match counts as applied.
// @Tags Continue-later queue
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} QueueItemResponse "Closed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/queue/{id}/complete [post]
func (ac *ApplyController) CompleteQueueItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.CompleteQueueItem(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Dismiss a queue item
// @Description Drop this application; the match is rejected.
// @Tags Continue-later queue
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} QueueItemResponse "Closed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/queue/{id}/dismiss [post]
func (ac *ApplyController) DismissQueueItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.DismissQueueItem(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Unanswered questions inbox
// @Description Required form questions the bot could not answer, most frequent first.
// @Tags Questions
// @Produce json
// @Param status query string false "OPEN (default) or ANSWERED"
// @Success 200 {array} QuestionResponse "Questions"
// @Router /api/v1/questions [get]
func (ac *ApplyController) ListQuestions(c *gin.Context) httperror.AppError {
	var req ListQuestionsRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.ListQuestions(c.Request.Context(), userId, req)
	})
}

// @Summary Answer a question
// @Description Saved to your answer bank and reused on every future form.
// @Description Applications waiting only on answered questions go back to the queue.
// @Tags Questions
// @Accept json
// @Produce json
// @Param id path string true "Question id"
// @Param request body AnswerQuestionRequest true "Answer"
// @Success 200 {object} AnswerQuestionResponse "Answered"
// @Failure 400 {object} map[string]interface{} "Not one of the options"
// @Router /api/v1/questions/{id}/answer [post]
func (ac *ApplyController) AnswerQuestion(c *gin.Context) httperror.AppError {
	var req AnswerQuestionRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.AnswerQuestion(c.Request.Context(), userId, c.Param("id"), req)
	})
}

func (ac *ApplyController) respond(c *gin.Context, status int, call func(userId string) (any, httperror.AppError)) httperror.AppError {
	userId, err := common.ExtractUserIdFromCtx(c.Request.Context())
	if err != nil {
		return err
	}

	resp, err := call(userId)
	if err != nil {
		return err
	}
	c.JSON(status, resp)

	return nil
}

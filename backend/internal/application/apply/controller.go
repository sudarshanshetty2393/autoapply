package apply

import (
	"mime"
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

// @Summary Submit one job for real
// @Description After a dry run that filled the whole form, the worker fills it again and submits it, even with dry run on.
// @Description Needs APPLY_SUBMITENABLED=true on the server and a form the bot can submit (Greenhouse, Lever).
// @Tags Apply
// @Produce json
// @Param matchId path string true "Match id"
// @Success 202 {object} DryRunResponse "Queued"
// @Failure 409 {object} map[string]interface{} "Switched off, no complete dry run, running or already applied"
// @Router /api/v1/apply/submit/{matchId} [post]
func (ac *ApplyController) SubmitNow(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusAccepted, func(userId string) (any, httperror.AppError) {
		return ac.applyService.QueueSubmit(c.Request.Context(), userId, c.Param("matchId"))
	})
}

// @Summary Manual apply list
// @Description Jobs the bot can't submit: companies set to apply by hand, job boards without a form handler, and
// @Description forms that hit a CAPTCHA, a login wall or an unanswered required question. Highest priority first
// @Description (company tier, then match score, then freshness), with the pending badge count.
// @Tags Manual apply
// @Produce json
// @Param status query string false "PENDING (default), REQUEUED, APPLIED, SKIPPED, SNOOZED, EXPIRED, ARCHIVED, BOT_DONE; comma-separated"
// @Param reason query string false "MANUAL_COMPANY, NO_HANDLER, CAPTCHA, LOGIN_REQUIRED, NEEDS_INPUT or INTERRUPTED"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} ManualListResponse "Items"
// @Router /api/v1/manual-apply [get]
func (ac *ApplyController) ListManual(c *gin.Context) httperror.AppError {
	var req ListManualRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.ListManual(c.Request.Context(), userId, req)
	})
}

// @Summary Get a Manual apply item
// @Description The item with every answer the bot filled and its open questions.
// @Tags Manual apply
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} ManualItemResponse "Item"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/manual-apply/{id} [get]
func (ac *ApplyController) GetManualItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.GetManualItem(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Details for applying by hand
// @Description The direct job link, the JD snapshot, a download link for the chosen resume version, and a copy
// @Description panel: phone, email, LinkedIn, GitHub, notice period, current and expected CTC, prepared answers.
// @Tags Manual apply
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} ManualDetailsResponse "Details"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/manual-apply/{id}/details [get]
func (ac *ApplyController) GetManualDetails(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.GetManualDetails(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Manual apply item screenshot
// @Description Streams the screenshot of how far the bot got (forms it stopped on).
// @Tags Manual apply
// @Produce image/jpeg
// @Param id path string true "Item id"
// @Success 200 {file} file "JPEG"
// @Failure 404 {object} map[string]interface{} "No screenshot"
// @Router /api/v1/manual-apply/{id}/screenshot [get]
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

// @Summary Resume for a Manual apply item
// @Description Downloads the exact resume version chosen for this job, under its original file name.
// @Tags Manual apply
// @Produce application/pdf
// @Param id path string true "Item id"
// @Success 200 {file} file "PDF"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/manual-apply/{id}/resume [get]
func (ac *ApplyController) GetManualResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := ac.applyService.ResumeFile(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	defer func() { _ = file.Body.Close() }()

	c.DataFromReader(http.StatusOK, file.SizeBytes, file.ContentType, file.Body, map[string]string{
		"Content-Disposition":    mime.FormatMediaType("attachment", map[string]string{"filename": file.FileName}),
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	})

	return nil
}

// @Summary Mark applied by hand
// @Description You applied yourself: the match counts as applied and the application goes to history with the resume used.
// @Tags Manual apply
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} ManualItemResponse "Closed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/manual-apply/{id}/applied [post]
func (ac *ApplyController) MarkManualApplied(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.MarkManualApplied(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Skip a Manual apply item
// @Description Hide it for good; the match is rejected so re-matching leaves it alone.
// @Tags Manual apply
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} ManualItemResponse "Closed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/manual-apply/{id}/skip [post]
func (ac *ApplyController) SkipManualItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.SkipManualItem(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Snooze a Manual apply item
// @Description Hide it until tomorrow (MANUAL_SNOOZEDAYS) at the start of your active hours.
// @Tags Manual apply
// @Produce json
// @Param id path string true "Item id"
// @Success 200 {object} ManualItemResponse "Snoozed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/manual-apply/{id}/snooze [post]
func (ac *ApplyController) SnoozeManualItem(c *gin.Context) httperror.AppError {
	return ac.respond(c, http.StatusOK, func(userId string) (any, httperror.AppError) {
		return ac.applyService.SnoozeManualItem(c.Request.Context(), userId, c.Param("id"))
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

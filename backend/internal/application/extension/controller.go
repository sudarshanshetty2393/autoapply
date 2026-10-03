package extension

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type ExtensionController struct {
	extensionService ExtensionService
	applyService     apply.ApplyService
}

func NewExtensionController(extensionService ExtensionService, applyService apply.ApplyService) *ExtensionController {
	return &ExtensionController{
		extensionService: extensionService,
		applyService:     applyService,
	}
}

// @Summary Create an extension token
// @Description The token is shown only in this response; the extension sends it as "Authorization: Bearer <token>".
// @Tags Extension
// @Accept json
// @Produce json
// @Param request body CreateTokenRequest true "Name"
// @Success 200 {object} NewTokenResponse "Token"
// @Failure 409 {object} map[string]interface{} "Too many tokens"
// @Router /api/v1/extension/tokens [post]
func (ec *ExtensionController) CreateToken(c *gin.Context) httperror.AppError {
	var req CreateTokenRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.extensionService.CreateToken(c.Request.Context(), userId, req)
	})
}

// @Summary List extension tokens
// @Tags Extension
// @Produce json
// @Success 200 {array} TokenResponse "Tokens"
// @Router /api/v1/extension/tokens [get]
func (ec *ExtensionController) ListTokens(c *gin.Context) httperror.AppError {
	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.extensionService.ListTokens(c.Request.Context(), userId)
	})
}

// @Summary Revoke an extension token
// @Tags Extension
// @Produce json
// @Param id path string true "Token id"
// @Success 200 {object} MessageResponse "Revoked"
// @Router /api/v1/extension/tokens/{id} [delete]
func (ec *ExtensionController) RevokeToken(c *gin.Context) httperror.AppError {
	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.extensionService.RevokeToken(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Open queue items (extension)
// @Description Continue-later items that are still open. Accepts the session cookie or an extension token.
// @Tags Extension
// @Produce json
// @Security ExtensionToken
// @Success 200 {object} apply.QueueListResponse "Items"
// @Router /api/v1/extension/queue [get]
func (ec *ExtensionController) ListQueue(c *gin.Context) httperror.AppError {
	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.applyService.ListQueue(c.Request.Context(), userId, apply.ListQueueRequest{Status: "OPEN"})
	})
}

// @Summary Fill data for a queue item (extension)
// @Description Profile fields, saved answers, the answers already mapped for this form and the resume link.
// @Tags Extension
// @Produce json
// @Security ExtensionToken
// @Param id path string true "Queue item id"
// @Success 200 {object} apply.FillDataResponse "Fill data"
// @Router /api/v1/extension/queue/{id}/fill-data [get]
func (ec *ExtensionController) FillData(c *gin.Context) httperror.AppError {
	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.applyService.FillData(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Resume for a queue item (extension)
// @Description The exact resume version chosen for this application.
// @Tags Extension
// @Produce application/pdf
// @Security ExtensionToken
// @Param id path string true "Queue item id"
// @Success 200 {file} file "PDF"
// @Router /api/v1/extension/queue/{id}/resume [get]
func (ec *ExtensionController) Resume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := ec.applyService.ResumeFile(ctx, userId, c.Param("id"))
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

// @Summary Mark a queue item applied (extension)
// @Description Moves the item to history (origin EXTENSION); answers typed in the form are saved to the answer bank.
// @Tags Extension
// @Accept json
// @Produce json
// @Security ExtensionToken
// @Param id path string true "Queue item id"
// @Param request body apply.ExtensionCompleteRequest false "New answers"
// @Success 200 {object} apply.QueueItemResponse "Closed item"
// @Failure 409 {object} map[string]interface{} "Already closed"
// @Router /api/v1/extension/queue/{id}/complete [post]
func (ec *ExtensionController) Complete(c *gin.Context) httperror.AppError {
	var req apply.ExtensionCompleteRequest
	if c.Request.ContentLength > 0 {
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
		}
	}

	return ec.respond(c, func(userId string) (any, httperror.AppError) {
		return ec.applyService.CompleteFromExtension(c.Request.Context(), userId, c.Param("id"), req)
	})
}

func (ec *ExtensionController) respond(c *gin.Context, call func(userId string) (any, httperror.AppError)) httperror.AppError {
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

package payment

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

const maxWebhookBytes = 256 << 10

type PaymentController struct {
	paymentService PaymentService
}

func NewPaymentController(paymentService PaymentService) *PaymentController {
	return &PaymentController{paymentService: paymentService}
}

// @Summary What I can buy
// @Description Pro, Pro+ and the credit pack with what each would cost and do for this user now.
// @Tags Payments
// @Produce json
// @Success 200 {object} OffersResponse "Offers"
// @Router /api/v1/payments/offers [get]
func (pc *PaymentController) Offers(c *gin.Context) httperror.AppError {
	return forUser(c, func(userId string) (any, httperror.AppError) {
		return pc.paymentService.Offers(c.Request.Context(), userId)
	})
}

// @Summary My payments
// @Tags Payments
// @Produce json
// @Success 200 {array} PaymentResponse "Payments"
// @Router /api/v1/payments [get]
func (pc *PaymentController) Mine(c *gin.Context) httperror.AppError {
	return forUser(c, func(userId string) (any, httperror.AppError) {
		return pc.paymentService.Mine(c.Request.Context(), userId)
	})
}

// @Summary Start a payment
// @Description Makes the order; the browser then opens the payment provider's page with the session id.
// @Tags Payments
// @Accept json
// @Produce json
// @Param request body StartRequest true "What to buy"
// @Success 200 {object} StartResponse "Session"
// @Router /api/v1/payments [post]
func (pc *PaymentController) Start(c *gin.Context) httperror.AppError {
	var req StartRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return forUser(c, func(userId string) (any, httperror.AppError) {
		return pc.paymentService.Start(c.Request.Context(), userId, req)
	})
}

// @Summary Did my payment go through?
// @Description Asks the payment provider, and gives what was bought when it did.
// @Tags Payments
// @Produce json
// @Param id path string true "Payment id"
// @Success 200 {object} CheckResponse "State"
// @Router /api/v1/payments/{id}/check [post]
func (pc *PaymentController) Check(c *gin.Context) httperror.AppError {
	return forUser(c, func(userId string) (any, httperror.AppError) {
		return pc.paymentService.Check(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Payment events (Cashfree)
// @Description Signed by Cashfree; no login.
// @Tags Payments
// @Accept json
// @Success 200 "Taken"
// @Router /api/v1/payments/webhook [post]
func (pc *PaymentController) Webhook(c *gin.Context) httperror.AppError {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBytes))
	if err != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, "unreadable event")
	}
	if err := pc.paymentService.Webhook(c.Request.Context(), c.GetHeader("x-webhook-timestamp"), c.GetHeader("x-webhook-signature"),
		body); err != nil {
		return err
	}
	c.Status(http.StatusOK)

	return nil
}

// @Summary Every payment (admin)
// @Tags Admin
// @Produce json
// @Success 200 {array} AdminPaymentResponse "Payments"
// @Router /api/v1/admin/payments [get]
func (pc *PaymentController) All(c *gin.Context) httperror.AppError {
	return forUser(c, func(string) (any, httperror.AppError) { return pc.paymentService.All(c.Request.Context()) })
}

// @Summary Refund a payment (admin)
// @Description Returns the whole amount and takes back what it gave.
// @Tags Admin
// @Produce json
// @Param id path string true "Payment id"
// @Success 200 {object} PaymentResponse "Payment"
// @Router /api/v1/admin/payments/{id}/refund [post]
func (pc *PaymentController) Refund(c *gin.Context) httperror.AppError {
	return forUser(c, func(adminId string) (any, httperror.AppError) {
		return pc.paymentService.Refund(c.Request.Context(), adminId, c.Param("id"))
	})
}

func forUser(c *gin.Context, do func(userId string) (any, httperror.AppError)) httperror.AppError {
	userId, err := common.ExtractUserIdFromCtx(c.Request.Context())
	if err != nil {
		return err
	}
	resp, err := do(userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

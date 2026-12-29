package account

import (
	"context"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

// DeleteRequest confirms with the account's own email.
type DeleteRequest struct {
	Email string `json:"email" validate:"required,max=320"`
}

type AccountController struct {
	accountService AccountService
	cookieSecure   bool
}

func NewAccountController(accountService AccountService, cookieSecure bool) *AccountController {
	return &AccountController{accountService: accountService, cookieSecure: cookieSecure}
}

// @Summary Download my data
// @Description A zip with everything kept about the user and their resumes.
// @Tags Account
// @Produce application/zip
// @Success 200 {file} file "Zip"
// @Router /api/v1/account/export [get]
func (ac *AccountController) Export(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	// made in full first, so a failure is an error and not a broken download
	file, fileErr := os.CreateTemp("", "jobstride-data-*.zip")
	if fileErr != nil {
		return failed(ctx, userId, fileErr)
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()
	if err := ac.accountService.Export(ctx, userId, file); err != nil {
		return failed(ctx, userId, err)
	}
	size, fileErr := file.Seek(0, io.SeekCurrent)
	if fileErr == nil {
		_, fileErr = file.Seek(0, io.SeekStart)
	}
	if fileErr != nil {
		return failed(ctx, userId, fileErr)
	}
	c.DataFromReader(http.StatusOK, size, "application/zip", file, map[string]string{
		"Content-Disposition": `attachment; filename="jobstride-my-data.zip"`, "Cache-Control": "no-store",
	})

	return nil
}

func failed(ctx context.Context, userId string, err error) httperror.AppError {
	logger.GetLogger().ErrorCtx(ctx, "copying the data of user %s failed: %v", userId, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "Your data couldn't be collected. Try again in a moment.")
}

// @Summary Delete my account
// @Description Removes the account and everything in it at once. Payment records stay, without the user.
// @Tags Account
// @Accept json
// @Produce json
// @Param request body DeleteRequest true "The account's email, to confirm"
// @Success 200 {object} auth.MessageResponse "Deleted"
// @Router /api/v1/account/delete [post]
func (ac *AccountController) Delete(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	var req DeleteRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}
	if err := ac.accountService.Delete(ctx, userId, req.Email); err != nil {
		return err
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.SessionCookieName, "", -1, "/", "", ac.cookieSecure, true)
	c.JSON(http.StatusOK, auth.MessageResponse{Message: "account deleted"})

	return nil
}

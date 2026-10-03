package history

import (
	"encoding/csv"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type HistoryController struct {
	historyService HistoryService
}

func NewHistoryController(historyService HistoryService) *HistoryController {
	return &HistoryController{
		historyService: historyService,
	}
}

// @Summary Application history
// @Description Applications newest first. Dates are days in your timezone; dryRun=false hides dry runs.
// @Tags History
// @Produce json
// @Param company query string false "Company name contains"
// @Param status query string false "APPLIED, VIEWED, ASSESSMENT, INTERVIEW, OFFER, REJECTED or NO_RESPONSE"
// @Param resumeId query string false "Resume id"
// @Param from query string false "From date (YYYY-MM-DD)"
// @Param to query string false "To date, inclusive (YYYY-MM-DD)"
// @Param dryRun query string false "true or false"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} ApplicationListResponse "Applications"
// @Router /api/v1/applications [get]
func (hc *HistoryController) ListApplications(c *gin.Context) httperror.AppError {
	var req ListApplicationsRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return hc.respond(c, func(userId string) (any, httperror.AppError) {
		return hc.historyService.ListApplications(c.Request.Context(), userId, req)
	})
}

// @Summary Get an application
// @Description Full record: JD snapshot, exact resume version, every answer submitted and the status timeline.
// @Tags History
// @Produce json
// @Param id path string true "Application id"
// @Success 200 {object} ApplicationDetailResponse "Application"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/applications/{id} [get]
func (hc *HistoryController) GetApplication(c *gin.Context) httperror.AppError {
	return hc.respond(c, func(userId string) (any, httperror.AppError) {
		return hc.historyService.GetApplication(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Application screenshot
// @Description Streams the "before" (filled form) or "after" (confirmation) screenshot.
// @Tags History
// @Produce image/jpeg
// @Param id path string true "Application id"
// @Param which path string true "before or after"
// @Success 200 {file} file "JPEG"
// @Failure 404 {object} map[string]interface{} "No screenshot"
// @Router /api/v1/applications/{id}/screenshots/{which} [get]
func (hc *HistoryController) GetScreenshot(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := hc.historyService.GetScreenshot(ctx, userId, c.Param("id"), c.Param("which"))
	if err != nil {
		return err
	}
	defer func() { _ = file.Body.Close() }()

	c.DataFromReader(http.StatusOK, file.SizeBytes, file.ContentType, file.Body, map[string]string{
		"Cache-Control": "private, no-store", "X-Content-Type-Options": "nosniff",
	})

	return nil
}

// @Summary Change an application's status
// @Description APPLIED → VIEWED → ASSESSMENT → INTERVIEW → OFFER / REJECTED / NO_RESPONSE.
// @Description An OFFER stops applying when auto-stop on offer is on.
// @Tags History
// @Accept json
// @Produce json
// @Param id path string true "Application id"
// @Param request body ChangeStatusRequest true "New status"
// @Success 200 {object} ApplicationDetailResponse "Application"
// @Failure 409 {object} map[string]interface{} "Dry run"
// @Router /api/v1/applications/{id}/status [post]
func (hc *HistoryController) ChangeStatus(c *gin.Context) httperror.AppError {
	var req ChangeStatusRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return hc.respond(c, func(userId string) (any, httperror.AppError) {
		return hc.historyService.ChangeStatus(c.Request.Context(), userId, c.Param("id"), req)
	})
}

// @Summary Export history as CSV
// @Description Same filters as the list; at most HISTORY_MAXEXPORTROWS rows.
// @Tags History
// @Produce text/csv
// @Param company query string false "Company name contains"
// @Param status query string false "Status"
// @Param resumeId query string false "Resume id"
// @Param from query string false "From date (YYYY-MM-DD)"
// @Param to query string false "To date, inclusive (YYYY-MM-DD)"
// @Param dryRun query string false "true or false"
// @Success 200 {file} file "CSV"
// @Router /api/v1/applications/export.csv [get]
func (hc *HistoryController) ExportCSV(c *gin.Context) httperror.AppError {
	var req ListApplicationsRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	rows, err := hc.historyService.ExportCSV(ctx, userId, req)
	if err != nil {
		return err
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="applications.csv"`)
	c.Header("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)

	w := csv.NewWriter(c.Writer)
	_ = w.WriteAll(rows)

	return nil
}

// @Summary History stats
// @Description Applications per day, response rate per resume and per company tier.
// @Tags History
// @Produce json
// @Param days query int false "Days back (default HISTORY_STATSDAYS)"
// @Param dryRun query string false "true for dry runs, false (default) for real applications"
// @Success 200 {object} StatsResponse "Stats"
// @Router /api/v1/applications/stats [get]
func (hc *HistoryController) GetStats(c *gin.Context) httperror.AppError {
	var req StatsRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return hc.respond(c, func(userId string) (any, httperror.AppError) {
		return hc.historyService.GetStats(c.Request.Context(), userId, req)
	})
}

func (hc *HistoryController) respond(c *gin.Context, call func(userId string) (any, httperror.AppError)) httperror.AppError {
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

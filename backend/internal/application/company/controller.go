package company

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type CompanyController struct {
	companyService CompanyService
}

func NewCompanyController(companyService CompanyService) *CompanyController {
	return &CompanyController{
		companyService: companyService,
	}
}

type MessageResponse struct {
	Message string `json:"message"`
}

// @Summary List companies
// @Description The shared company directory, searchable by name, ATS and type, with each company's apply mode
// @Description (AUTO: the bot fills its forms; MANUAL: its jobs go to the Manual apply list) and your own override.
// @Tags Companies
// @Produce json
// @Param q query string false "Name contains"
// @Param ats query string false "GREENHOUSE, LEVER, ASHBY, ..."
// @Param type query string false "PRODUCT, STARTUP, MNC, SERVICE"
// @Param page query int false "Page (from 1)"
// @Param pageSize query int false "Page size (max 200)"
// @Success 200 {object} CompanyListResponse "Companies"
// @Router /api/v1/companies [get]
func (cc *CompanyController) ListCompanies(c *gin.Context) httperror.AppError {
	var req ListCompaniesRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := cc.companyService.ListCompanies(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Get a company
// @Description Company with its open jobs.
// @Tags Companies
// @Produce json
// @Param id path string true "Company id"
// @Success 200 {object} CompanyDetailResponse "Company"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/companies/{id} [get]
func (cc *CompanyController) GetCompany(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := cc.companyService.GetCompany(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Add a company by careers URL
// @Description Adds the company to the shared directory straight away (detectStatus PENDING). A background job then
// @Description opens the careers page to find its job board (Greenhouse, Lever, Ashby, Workday… or UNKNOWN), sets its
// @Description apply mode (MANUAL when there's no form handler or the page needs a sign-in) and queues the first crawl.
// @Tags Companies
// @Accept json
// @Produce json
// @Param request body AddCompanyRequest true "Careers URL"
// @Success 200 {object} AddCompanyResponse "Added (or already listed)"
// @Failure 400 {object} map[string]interface{} "Invalid URL"
// @Router /api/v1/companies [post]
func (cc *CompanyController) AddCompany(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req AddCompanyRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := cc.companyService.AddCompany(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Update a company (admin)
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "Company id"
// @Param request body UpdateCompanyRequest true "Changes"
// @Success 200 {object} CompanyResponse "Company"
// @Router /api/v1/admin/companies/{id} [post]
func (cc *CompanyController) UpdateCompany(c *gin.Context) httperror.AppError {
	var req UpdateCompanyRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := cc.companyService.UpdateCompany(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Crawl a company now (admin)
// @Tags Admin
// @Produce json
// @Param id path string true "Company id"
// @Success 200 {object} MessageResponse "Queued"
// @Router /api/v1/admin/companies/{id}/crawl [post]
func (cc *CompanyController) CrawlNow(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	if _, err := cc.companyService.GetCompany(ctx, "", c.Param("id")); err != nil {
		return err
	}

	if err := cc.companyService.QueueCrawl(ctx, c.Param("id")); err != nil {
		return err
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "crawl queued"})

	return nil
}

// @Summary Set your apply mode for a company
// @Description Your own choice for this company, overriding its apply mode for your applications only:
// @Description AUTO lets the bot fill its forms (when a handler exists), MANUAL sends its jobs to your Manual apply list.
// @Description An empty applyMode clears your choice.
// @Tags Companies
// @Accept json
// @Produce json
// @Param id path string true "Company id"
// @Param request body SetApplyModeRequest true "Apply mode"
// @Success 200 {object} CompanyResponse "Company"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/companies/{id}/apply-mode [post]
func (cc *CompanyController) SetMyApplyMode(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req SetApplyModeRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := cc.companyService.SetMyApplyMode(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

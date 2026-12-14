package searchprofile

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type SearchProfileController struct {
	searchProfileService SearchProfileService
}

func NewSearchProfileController(searchProfileService SearchProfileService) *SearchProfileController {
	return &SearchProfileController{
		searchProfileService: searchProfileService,
	}
}

// @Summary List search profiles
// @Tags Search profiles
// @Produce json
// @Success 200 {array} SearchProfileResponse "Search profiles"
// @Router /api/v1/search-profiles [get]
func (sc *SearchProfileController) ListSearchProfiles(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := sc.searchProfileService.ListSearchProfiles(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Get a search profile
// @Tags Search profiles
// @Produce json
// @Param id path string true "Search profile id"
// @Success 200 {object} SearchProfileResponse "Search profile"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/search-profiles/{id} [get]
func (sc *SearchProfileController) GetSearchProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := sc.searchProfileService.GetSearchProfile(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Create a search profile
// @Description Every field is optional; missing ones come from the SEARCH_DEFAULT* env settings.
// @Tags Search profiles
// @Accept json
// @Produce json
// @Param request body SearchProfileRequest true "Settings"
// @Success 200 {object} SearchProfileResponse "Created"
// @Failure 400 {object} map[string]interface{} "Invalid settings"
// @Failure 409 {object} map[string]interface{} "Too many search profiles"
// @Router /api/v1/search-profiles [post]
func (sc *SearchProfileController) CreateSearchProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req SearchProfileRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := sc.searchProfileService.CreateSearchProfile(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Update a search profile
// @Description Send only the fields that change. maxCtcLpa 0 removes the maximum.
// @Tags Search profiles
// @Accept json
// @Produce json
// @Param id path string true "Search profile id"
// @Param request body SearchProfileRequest true "Changes"
// @Success 200 {object} SearchProfileResponse "Updated"
// @Failure 400 {object} map[string]interface{} "Invalid settings"
// @Router /api/v1/search-profiles/{id} [post]
func (sc *SearchProfileController) UpdateSearchProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req SearchProfileRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := sc.searchProfileService.UpdateSearchProfile(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Delete a search profile
// @Tags Search profiles
// @Produce json
// @Param id path string true "Search profile id"
// @Success 200 {object} MessageResponse "Deleted"
// @Router /api/v1/search-profiles/{id} [delete]
func (sc *SearchProfileController) DeleteSearchProfile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := sc.searchProfileService.DeleteSearchProfile(ctx, userId, c.Param("id")); err != nil {
		return err
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "search profile deleted"})

	return nil
}

// @Summary What a search can pick from
// @Description Indian cities and countries for places (CITY:<key>, COUNTRY:<code>), and experience bands
// @Tags Search profiles
// @Produce json
// @Success 200 {object} SearchOptionsResponse "Options"
// @Router /api/v1/search-options [get]
func (sc *SearchProfileController) GetSearchOptions(c *gin.Context) httperror.AppError {
	c.JSON(http.StatusOK, sc.searchProfileService.SearchOptions())

	return nil
}

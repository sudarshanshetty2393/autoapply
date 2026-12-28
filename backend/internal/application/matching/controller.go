package matching

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

// ApprovedLister puts an approved match in the Manual apply list (the apply service; it does nothing while the bot is on).
type ApprovedLister interface {
	ListApproved(ctx context.Context, userId string, matchId string) httperror.AppError
}

type MatchingController struct {
	matchingService MatchingService
	approved        ApprovedLister
}

func NewMatchingController(matchingService MatchingService, approved ApprovedLister) *MatchingController {
	return &MatchingController{
		matchingService: matchingService,
		approved:        approved,
	}
}

// @Summary List matched jobs
// @Description Your matches, best first (company tier, score, freshness). status takes a comma-separated list (REVIEW,QUEUED,...).
// @Tags Matching
// @Produce json
// @Param status query string false "Statuses"
// @Param profileId query string false "Search profile id"
// @Param minScore query number false "Minimum score"
// @Param sort query string false "new: newest posting first (default: best first)"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} MatchListResponse "Matches"
// @Router /api/v1/jobs/matched [get]
func (mc *MatchingController) ListMatches(c *gin.Context) httperror.AppError {
	var req ListMatchesRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.ListMatches(c.Request.Context(), userId, req)
	})
}

// @Summary Get a match
// @Description Score breakdown, missing skills, chosen resume and the JD analysis.
// @Tags Matching
// @Produce json
// @Param id path string true "Match id"
// @Success 200 {object} MatchDetailResponse "Match"
// @Router /api/v1/jobs/matched/{id} [get]
func (mc *MatchingController) GetMatch(c *gin.Context) httperror.AppError {
	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.GetMatch(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Approve a match
// @Description Review-first mode: send the match to the apply queue, optionally with another usable resume.
// @Tags Matching
// @Accept json
// @Produce json
// @Param id path string true "Match id"
// @Param request body ApproveRequest false "Optional resume"
// @Success 200 {object} MatchResponse "Queued match"
// @Failure 409 {object} map[string]interface{} "Not waiting for review"
// @Router /api/v1/jobs/matched/{id}/approve [post]
func (mc *MatchingController) ApproveMatch(c *gin.Context) httperror.AppError {
	var req ApproveRequest
	if c.Request.ContentLength > 0 {
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
		}
	}

	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		ctx := c.Request.Context()
		match, err := mc.matchingService.ApproveMatch(ctx, userId, c.Param("id"), req)
		if err != nil {
			return nil, err
		}
		if listErr := mc.approved.ListApproved(ctx, userId, match.Id); listErr != nil {
			// approved all the same: the next apply pass lists it
			logger.GetLogger().WarnCtx(ctx, "listing approved match %s failed: %s", match.Id, listErr.Message)
		}
		return match, nil
	})
}

// @Summary Open a match
// @Description On a plan that limits matches, uses one of the period's match views; opening it again is free.
// @Tags Matching
// @Produce json
// @Param id path string true "Match id"
// @Success 200 {object} MatchDetailResponse "The match in full"
// @Failure 402 {object} map[string]interface{} "No match views left"
// @Router /api/v1/jobs/matched/{id}/open [post]
func (mc *MatchingController) OpenMatch(c *gin.Context) httperror.AppError {
	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.OpenMatch(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary Reject a match
// @Description Never apply to this job.
// @Tags Matching
// @Produce json
// @Param id path string true "Match id"
// @Success 200 {object} MatchResponse "Rejected match"
// @Router /api/v1/jobs/matched/{id}/reject [post]
func (mc *MatchingController) RejectMatch(c *gin.Context) httperror.AppError {
	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.RejectMatch(c.Request.Context(), userId, c.Param("id"))
	})
}

// @Summary List skipped jobs
// @Description Jobs your filters rejected, with the stage and reason, to tune your settings.
// @Tags Matching
// @Produce json
// @Param stage query string false "DEDUP, FRESHNESS, TITLE, LOCATION, EXPERIENCE, COMPANY, CTC, SKILLS, SCORE"
// @Param profileId query string false "Search profile id"
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} SkippedListResponse "Skipped jobs"
// @Router /api/v1/jobs/skipped [get]
func (mc *MatchingController) ListSkipped(c *gin.Context) httperror.AppError {
	var req ListSkippedRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.ListSkipped(c.Request.Context(), userId, req)
	})
}

// @Summary List salary bands
// @Description Estimated CTC bands (LPA) per company and level; your own bands are marked yours.
// @Tags Matching
// @Produce json
// @Param companyId query string false "Company id"
// @Success 200 {array} SalaryBandResponse "Bands"
// @Router /api/v1/salary-bands [get]
func (mc *MatchingController) ListSalaryBands(c *gin.Context) httperror.AppError {
	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.ListSalaryBands(c.Request.Context(), userId, c.Query("companyId"))
	})
}

// @Summary Set your own salary band
// @Description Overrides the shared estimate for you only, then re-runs your matching.
// @Tags Matching
// @Accept json
// @Produce json
// @Param request body SaveSalaryBandRequest true "Band"
// @Success 200 {object} SalaryBandResponse "Saved band"
// @Router /api/v1/salary-bands [post]
func (mc *MatchingController) SaveSalaryBand(c *gin.Context) httperror.AppError {
	var req SaveSalaryBandRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return mc.respond(c, func(userId string) (any, httperror.AppError) {
		return mc.matchingService.SaveSalaryBand(c.Request.Context(), userId, req)
	})
}

func (mc *MatchingController) respond(c *gin.Context, call func(userId string) (any, httperror.AppError)) httperror.AppError {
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

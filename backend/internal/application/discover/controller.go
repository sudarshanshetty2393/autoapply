package discover

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type DiscoverController struct {
	discoverService DiscoverService
	maxBodyBytes    int64
}

// bytesPerChar: room for a pasted description in JSON (most characters take one byte, some four).
const bytesPerChar = 4

func NewDiscoverController(discoverService DiscoverService, settings Settings) *DiscoverController {
	return &DiscoverController{discoverService: discoverService, maxBodyBytes: int64(settings.MaxTextChars) * bytesPerChar}
}

// @Summary Find jobs
// @Description Every open job we read, scored for the resume in use, best first.
// @Tags Find jobs
// @Produce json
// @Param q query string false "Words in the title or company"
// @Param mine query boolean false "Narrow to my search"
// @Param saved query boolean false "Only saved jobs"
// @Param followed query boolean false "Only at companies I follow"
// @Param kinds query string false "Job categories, comma-separated"
// @Param cities query string false "City keys, comma-separated"
// @Param modes query string false "REMOTE, HYBRID, ONSITE"
// @Param band query string false "FRESHER, JUNIOR, MID or SENIOR"
// @Param skill query string false "A skill the job mentions"
// @Param companyId query string false "Company id"
// @Param abroad query boolean false "Also jobs outside India"
// @Param days query integer false "Posted within days"
// @Param minFit query integer false "Lowest fit"
// @Param sort query string false "fit or new"
// @Param page query integer false "Page"
// @Success 200 {object} ListResponse "Jobs"
// @Router /api/v1/discover/jobs [get]
func (dc *DiscoverController) List(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	var req ListRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := dc.discoverService.List(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Get a job with how well it fits
// @Description The posting, the parts of its score, and people searches for a referral.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} DetailResponse "Job"
// @Router /api/v1/discover/jobs/{id} [get]
func (dc *DiscoverController) Get(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.discoverService.Get(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Save a job for later
// @Description Save a job for later.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 204 "Done"
// @Router /api/v1/discover/jobs/{id}/save [post]
func (dc *DiscoverController) Save(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := dc.discoverService.Save(ctx, userId, c.Param("id"), true); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)

	return nil
}

// @Summary Remove a saved job
// @Description Remove a saved job.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 204 "Done"
// @Router /api/v1/discover/jobs/{id}/unsave [post]
func (dc *DiscoverController) Unsave(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := dc.discoverService.Save(ctx, userId, c.Param("id"), false); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)

	return nil
}

// @Summary Add a job to my matches
// @Description Puts the job in review, whatever the search says about it; it can then be tailored for and approved.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} PickResponse "The match"
// @Router /api/v1/discover/jobs/{id}/pick [post]
func (dc *DiscoverController) Pick(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.discoverService.Pick(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Have the AI read my resume against the job
// @Description One of the plan's AI reviews.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} DetailResponse "Job with its review"
// @Router /api/v1/discover/jobs/{id}/review [post]
func (dc *DiscoverController) Review(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.discoverService.Review(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Open a job
// @Description On a plan that limits jobs, uses one of the period's job views; opening it again is free.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} DetailResponse "The job in full"
// @Failure 402 {object} map[string]interface{} "No job views left"
// @Router /api/v1/discover/jobs/{id}/open [post]
func (dc *DiscoverController) Open(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.discoverService.Open(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Compare a job with a resume
// @Description Each skill the job asks for, where the posting says so, and the resume's own lines that show it. No AI.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Param resumeId query string false "One of the user's resumes; by default the one in use"
// @Success 200 {object} CompareResponse "Comparison"
// @Router /api/v1/discover/jobs/{id}/compare [get]
func (dc *DiscoverController) Compare(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	resp, err := dc.discoverService.Compare(ctx, userId, c.Param("id"), c.Query("resumeId"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Draft a cover letter or answer
// @Description Written from the resume; sentences it does not support are taken out. Nothing is sent or stored.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Accept json
// @Param request body DraftRequest true "What to write"
// @Success 200 {object} DraftResponse "Draft"
// @Router /api/v1/discover/jobs/{id}/draft [post]
func (dc *DiscoverController) Draft(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, dc.maxBodyBytes)
	var req DraftRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := dc.discoverService.Draft(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// referralOf answers with what do makes of the user's referral for the job in the address.
func referralOf(
	c *gin.Context, do func(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError),
) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	resp, err := do(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Ask for a referral
// @Description People at the company to ask and what to send them. One credit per job, only when enough people are found; nothing is sent.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} ReferralResponse "Referral"
// @Router /api/v1/discover/jobs/{id}/referral [post]
func (dc *DiscoverController) AskReferral(c *gin.Context) httperror.AppError {
	return referralOf(c, dc.discoverService.AskReferral)
}

// @Summary Write the referral texts again
// @Description The AI writes the message and the note again, a few times per job.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} ReferralResponse "Referral"
// @Router /api/v1/discover/jobs/{id}/referral/rewrite [post]
func (dc *DiscoverController) RewriteReferral(c *gin.Context) httperror.AppError {
	return referralOf(c, dc.discoverService.RewriteReferral)
}

// @Summary Edit the referral texts
// @Description Keeps the user's own wording.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Accept json
// @Param request body ReferralTexts true "The texts"
// @Success 200 {object} ReferralResponse "Referral"
// @Router /api/v1/discover/jobs/{id}/referral/texts [post]
func (dc *DiscoverController) EditReferral(c *gin.Context) httperror.AppError {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, dc.maxBodyBytes)
	var req ReferralTexts
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return referralOf(c, func(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError) {
		return dc.discoverService.EditReferral(ctx, userId, jobId, req)
	})
}

// @Summary Mark a person
// @Description Asked, replied, or not the right person (then the next one found is shown).
// @Tags Find jobs
// @Produce json
// @Param id path string true "Job id"
// @Accept json
// @Param request body MarkPersonRequest true "The person"
// @Success 200 {object} ReferralResponse "Referral"
// @Router /api/v1/discover/jobs/{id}/referral/person [post]
func (dc *DiscoverController) MarkPerson(c *gin.Context) httperror.AppError {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, dc.maxBodyBytes)
	var req MarkPersonRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	return referralOf(c, func(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError) {
		return dc.discoverService.MarkPerson(ctx, userId, jobId, req)
	})
}

// @Summary Check a job from elsewhere
// @Description By its link when we have the job, else by its pasted description.
// @Tags Find jobs
// @Produce json
// @Accept json
// @Param request body CheckRequest true "The job"
// @Success 200 {object} CheckResponse "How it fits"
// @Router /api/v1/discover/check [post]
func (dc *DiscoverController) Check(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, dc.maxBodyBytes)
	var req CheckRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := dc.discoverService.Check(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Follow a company
// @Description Follow a company: new jobs there that fit you are sent as an alert and listed under Following.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Company id"
// @Success 204 "Done"
// @Router /api/v1/discover/companies/{id}/follow [post]
func (dc *DiscoverController) Follow(c *gin.Context) httperror.AppError {
	return dc.follow(c, true)
}

// @Summary Stop following a company
// @Description Stop following a company: new jobs there that fit you are sent as an alert and listed under Following.
// @Tags Find jobs
// @Produce json
// @Param id path string true "Company id"
// @Success 204 "Done"
// @Router /api/v1/discover/companies/{id}/unfollow [post]
func (dc *DiscoverController) Unfollow(c *gin.Context) httperror.AppError {
	return dc.follow(c, false)
}

func (dc *DiscoverController) follow(c *gin.Context, follow bool) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := dc.discoverService.Follow(ctx, userId, c.Param("id"), follow); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)

	return nil
}

// @Summary Companies I follow
// @Description The ids of the companies you follow.
// @Tags Find jobs
// @Produce json
// @Success 200 {object} FollowedResponse "Company ids"
// @Router /api/v1/discover/followed [get]
func (dc *DiscoverController) Followed(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := dc.discoverService.Followed(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

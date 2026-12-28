package job

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type JobController struct {
	jobService JobService
}

func NewJobController(jobService JobService) *JobController {
	return &JobController{
		jobService: jobService,
	}
}

// @Summary Get a job
// @Description One normalized job posting (shared data), with its full description.
// @Tags Jobs
// @Produce json
// @Param id path string true "Job id"
// @Success 200 {object} JobResponse "Job"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/jobs/{id} [get]
func (jc *JobController) GetJob(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := jc.jobService.GetJob(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

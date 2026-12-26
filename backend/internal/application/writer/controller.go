package writer

import (
	"context"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type WriterController struct {
	writerService WriterService
	maxBodyBytes  int64
}

// a request holds the source twice at most (as text, or escaped in JSON) and a job description of up to 4 bytes a letter
const bodyFactor = 4

func NewWriterController(writerService WriterService, settings Settings) *WriterController {
	return &WriterController{
		writerService: writerService, maxBodyBytes: int64(bodyFactor * (settings.MaxSourceBytes + settings.MaxTargetChars)),
	}
}

// respond runs a request for the signed-in user and answers with what it returns (nil: no content).
func respond(c *gin.Context, run func(ctx context.Context, userId string) (any, httperror.AppError)) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	resp, err := run(ctx, userId)
	if err != nil {
		return err
	}
	if resp == nil {
		c.Status(http.StatusNoContent)
		return nil
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

func bind[T any](c *gin.Context, limit int64, req *T) httperror.AppError {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	if err := c.ShouldBindJSON(req); err != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(err, req))
	}

	return nil
}

// @Summary List written resumes
// @Description The resumes you wrote in the resume writer, last changed first.
// @Tags Resume writer
// @Produce json
// @Success 200 {object} ListResponse "Written resumes"
// @Router /api/v1/writer/resumes [get]
func (wc *WriterController) List(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.List(ctx, userId)
	})
}

// @Summary Start a written resume
// @Description From an example (BLANK), one of your resumes (RESUME) or pasted LaTeX (PASTE).
// @Tags Resume writer
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Where to start"
// @Success 200 {object} DetailResponse "The new resume"
// @Failure 409 {object} map[string]interface{} "Too many, or your resume isn't read yet"
// @Router /api/v1/writer/resumes [post]
func (wc *WriterController) Create(c *gin.Context) httperror.AppError {
	var req CreateRequest
	if err := bind(c, wc.maxBodyBytes, &req); err != nil {
		return err
	}

	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Create(ctx, userId, req)
	})
}

// @Summary Get a written resume
// @Tags Resume writer
// @Produce json
// @Param id path string true "Written resume id"
// @Success 200 {object} DetailResponse "Source, settings and the state of its PDF"
// @Router /api/v1/writer/resumes/{id} [get]
func (wc *WriterController) Get(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Get(ctx, userId, c.Param("id"))
	})
}

// @Summary Save a written resume
// @Description Refused when a newer revision is stored (edited in another tab).
// @Tags Resume writer
// @Accept json
// @Produce json
// @Param id path string true "Written resume id"
// @Param request body SaveRequest true "The resume, and the revision it was edited from"
// @Success 200 {object} SaveResponse "The new revision"
// @Failure 409 {object} map[string]interface{} "Changed in another tab"
// @Router /api/v1/writer/resumes/{id}/save [post]
func (wc *WriterController) Save(c *gin.Context) httperror.AppError {
	var req SaveRequest
	if err := bind(c, wc.maxBodyBytes, &req); err != nil {
		return err
	}

	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Save(ctx, userId, c.Param("id"), req)
	})
}

// @Summary Copy a written resume
// @Tags Resume writer
// @Produce json
// @Param id path string true "Written resume id"
// @Success 200 {object} DetailResponse "The copy"
// @Router /api/v1/writer/resumes/{id}/copy [post]
func (wc *WriterController) Copy(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Copy(ctx, userId, c.Param("id"))
	})
}

// @Summary Delete a written resume
// @Description A resume made from it for jobs stays.
// @Tags Resume writer
// @Param id path string true "Written resume id"
// @Success 204 "Deleted"
// @Router /api/v1/writer/resumes/{id}/delete [post]
func (wc *WriterController) Delete(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return nil, wc.writerService.Delete(ctx, userId, c.Param("id"))
	})
}

// @Summary Preview while editing
// @Description The page as it prints, the ATS report and problems in the source. Nothing is stored and no AI is used.
// @Tags Resume writer
// @Accept json
// @Produce json
// @Param request body PreviewRequest true "The resume as source, or as fields"
// @Success 200 {object} PreviewResponse "Page, report and problems"
// @Router /api/v1/writer/preview [post]
func (wc *WriterController) Preview(c *gin.Context) httperror.AppError {
	var req PreviewRequest
	if err := bind(c, wc.maxBodyBytes, &req); err != nil {
		return err
	}

	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Preview(ctx, userId, req)
	})
}

// @Summary Reword with AI
// @Description Rewords the summary and bullets (counted against the daily rewrites). Numbers, skills and names you
// @Description didn't write are put back. Nothing is stored.
// @Tags Resume writer
// @Accept json
// @Produce json
// @Param request body RewordRequest true "The resume"
// @Success 200 {object} RewordResponse "The reworded source"
// @Failure 429 {object} map[string]interface{} "Today's rewrites are used"
// @Router /api/v1/writer/reword [post]
func (wc *WriterController) Reword(c *gin.Context) httperror.AppError {
	var req RewordRequest
	if err := bind(c, wc.maxBodyBytes, &req); err != nil {
		return err
	}

	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Reword(ctx, userId, req)
	})
}

// @Summary Build the PDF
// @Description Prints the saved text in the background; read the resume again until printState is READY.
// @Tags Resume writer
// @Produce json
// @Param id path string true "Written resume id"
// @Success 200 {object} DetailResponse "The resume with its print state"
// @Router /api/v1/writer/resumes/{id}/print [post]
func (wc *WriterController) StartPrint(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.StartPrint(ctx, userId, c.Param("id"))
	})
}

// @Summary Use it for jobs
// @Description Makes the PDF one of your resumes (a draft to confirm), or a new version of the one it became before.
// @Tags Resume writer
// @Produce json
// @Param id path string true "Written resume id"
// @Success 200 {object} UseResponse "The resume it became"
// @Failure 409 {object} map[string]interface{} "PDF not ready, no free slot, or the resume is locked"
// @Router /api/v1/writer/resumes/{id}/use [post]
func (wc *WriterController) Use(c *gin.Context) httperror.AppError {
	return respond(c, func(ctx context.Context, userId string) (any, httperror.AppError) {
		return wc.writerService.Use(ctx, userId, c.Param("id"))
	})
}

// @Summary A written resume's PDF
// @Tags Resume writer
// @Produce application/pdf
// @Param id path string true "Written resume id"
// @Success 200 {file} file "PDF"
// @Failure 409 {object} map[string]interface{} "Not printed yet"
// @Router /api/v1/writer/resumes/{id}/pdf [get]
func (wc *WriterController) PDF(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	file, name, err := wc.writerService.File(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	defer func() { _ = file.Body.Close() }()
	c.DataFromReader(http.StatusOK, file.SizeBytes, contentTypePDF, file.Body, headers("inline", name))

	return nil
}

// @Summary A written resume as a LaTeX file
// @Description Compiles as it is on Overleaf.
// @Tags Resume writer
// @Produce application/x-tex
// @Param id path string true "Written resume id"
// @Success 200 {file} file "The .tex file"
// @Router /api/v1/writer/resumes/{id}/tex [get]
func (wc *WriterController) Tex(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()
	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}
	text, name, err := wc.writerService.Tex(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	for k, v := range headers("attachment", name) {
		c.Header(k, v)
	}
	c.Data(http.StatusOK, "application/x-tex; charset=utf-8", []byte(text))

	return nil
}

func headers(disposition string, name string) map[string]string {
	return map[string]string{
		"Content-Disposition":    mime.FormatMediaType(disposition, map[string]string{"filename": name}),
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	}
}

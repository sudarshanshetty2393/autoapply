package resume

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

// multipartOverhead allows room for form fields around the file itself.
const multipartOverhead = 512 << 10

type ResumeController struct {
	resumeService    ResumeService
	maxFileSizeBytes int64
	maxBuilderBytes  int64
}

func NewResumeController(resumeService ResumeService, settings Settings) *ResumeController {
	return &ResumeController{
		resumeService:    resumeService,
		maxFileSizeBytes: settings.MaxFileSizeBytes,
		maxBuilderBytes:  settings.Builder.MaxBodyBytes,
	}
}

// @Summary List resumes
// @Description Your resumes (drafts included) with lock state and versions in use, plus slots used.
// @Tags Resumes
// @Produce json
// @Success 200 {object} ResumeListResponse "Resumes"
// @Router /api/v1/resumes [get]
func (rc *ResumeController) ListResumes(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.ListResumes(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Get a resume
// @Description One resume with every version, extraction status and suggested skills.
// @Tags Resumes
// @Produce json
// @Param id path string true "Resume id"
// @Success 200 {object} ResumeDetailResponse "Resume"
// @Failure 404 {object} map[string]interface{} "Resume not found"
// @Router /api/v1/resumes/{id} [get]
func (rc *ResumeController) GetResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.GetResume(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Upload a resume
// @Description Upload a PDF (max RESUME_MAXFILESIZEMB) into a free slot. It starts as a DRAFT; nothing is extracted until confirm.
// @Tags Resumes
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "PDF file"
// @Param name formData string true "Resume name"
// @Param roleTags formData string false "Comma-separated role tags"
// @Success 200 {object} ResumeResponse "Draft resume"
// @Failure 409 {object} map[string]interface{} "All slots used"
// @Failure 413 {object} map[string]interface{} "File too large"
// @Failure 415 {object} map[string]interface{} "Not a PDF"
// @Failure 503 {object} map[string]interface{} "File storage is not configured"
// @Router /api/v1/resumes [post]
func (rc *ResumeController) UploadResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := rc.readFile(c)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.UploadResume(ctx, userId, UploadResumeRequest{
		Name:     c.PostForm("name"),
		RoleTags: splitTags(c.PostForm("roleTags")),
		File:     file,
	})
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Replace the file
// @Description Replaces the draft, or after the lock starts a new draft. The confirmed version stays in use until you confirm again.
// @Tags Resumes
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Resume id"
// @Param file formData file true "PDF file"
// @Success 200 {object} ResumeResponse "Resume with new draft"
// @Failure 409 {object} map[string]interface{} "Locked or identical file"
// @Router /api/v1/resumes/{id}/file [post]
func (rc *ResumeController) ReplaceFile(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := rc.readFile(c)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.ReplaceFile(ctx, userId, c.Param("id"), file)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Confirm a resume
// @Description The draft becomes the version in use, text extraction starts, and the resume locks for RESUME_LOCKHOURS (24 by default).
// @Tags Resumes
// @Produce json
// @Param id path string true "Resume id"
// @Success 200 {object} ResumeResponse "Confirmed resume"
// @Failure 409 {object} map[string]interface{} "Nothing to confirm"
// @Router /api/v1/resumes/{id}/confirm [post]
func (rc *ResumeController) ConfirmResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.ConfirmResume(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Update resume details
// @Description Rename, role tags (not while locked), active on/off and make default (confirmed resumes only). Send only what changes.
// @Tags Resumes
// @Accept json
// @Produce json
// @Param id path string true "Resume id"
// @Param request body UpdateResumeRequest true "Changes"
// @Success 200 {object} ResumeResponse "Updated resume"
// @Failure 409 {object} map[string]interface{} "Locked, not confirmed, or default rule"
// @Router /api/v1/resumes/{id} [post]
func (rc *ResumeController) UpdateResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req UpdateResumeRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := rc.resumeService.UpdateResume(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Confirm skill tags
// @Description Saves the skills you accept for this resume (normalized with the dictionary). Only these are used for matching.
// @Tags Resumes
// @Accept json
// @Produce json
// @Param id path string true "Resume id"
// @Param request body ConfirmSkillsRequest true "Skills"
// @Success 200 {object} ResumeResponse "Resume"
// @Router /api/v1/resumes/{id}/skills [post]
func (rc *ResumeController) ConfirmSkills(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req ConfirmSkillsRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := rc.resumeService.ConfirmSkills(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Correct what a resume is aimed at
// @Description Sets the role the resume targets and its main stack, most important first.
// @Description Matching uses them to pick the right resume for each job; the AI won't overwrite a correction.
// @Tags Resumes
// @Accept json
// @Produce json
// @Param id path string true "Resume id"
// @Param request body UpdateFocusRequest true "Role and main stack"
// @Success 200 {object} ResumeResponse "Resume"
// @Router /api/v1/resumes/{id}/focus [post]
func (rc *ResumeController) UpdateFocus(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req UpdateFocusRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := rc.resumeService.UpdateFocus(ctx, userId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Check a resume version again for ATS readiness
// @Description Runs the check again with today's keywords from the user's matches. No AI call; the stored reading is used.
// @Tags Resumes
// @Produce json
// @Param id path string true "Resume id"
// @Param versionId path string true "Version id"
// @Success 200 {object} VersionResponse "The version with its new report"
// @Failure 409 {object} map[string]interface{} "Not checked yet"
// @Router /api/v1/resumes/{id}/versions/{versionId}/ats [post]
func (rc *ResumeController) RecheckAts(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.RecheckAts(ctx, userId, c.Param("id"), c.Param("versionId"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Delete a resume
// @Description Drafts are removed with their files. Confirmed resumes are soft-deleted after the lock; files stay for history.
// @Tags Resumes
// @Produce json
// @Param id path string true "Resume id"
// @Success 200 {object} MessageResponse "Deleted"
// @Failure 409 {object} map[string]interface{} "Locked"
// @Router /api/v1/resumes/{id} [delete]
func (rc *ResumeController) DeleteResume(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := rc.resumeService.DeleteResume(ctx, userId, c.Param("id")); err != nil {
		return err
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "resume deleted"})

	return nil
}

// @Summary View a resume
// @Description Streams the PDF inline so the browser shows it. version=draft shows the draft.
// @Tags Resumes
// @Produce application/pdf
// @Param id path string true "Resume id"
// @Param version query string false "draft"
// @Success 200 {file} file "PDF"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/resumes/{id}/view [get]
func (rc *ResumeController) ViewResume(c *gin.Context) httperror.AppError {
	return rc.streamFile(c, c.Query("version"))
}

// @Summary View one version
// @Description Streams that exact version's PDF inline.
// @Tags Resumes
// @Produce application/pdf
// @Param id path string true "Resume id"
// @Param versionId path string true "Version id"
// @Success 200 {file} file "PDF"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/resumes/{id}/versions/{versionId}/view [get]
func (rc *ResumeController) ViewVersion(c *gin.Context) httperror.AppError {
	return rc.streamFile(c, c.Param("versionId"))
}

func (rc *ResumeController) streamFile(c *gin.Context, versionSelector string) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	file, err := rc.resumeService.GetFile(ctx, userId, c.Param("id"), versionSelector)
	if err != nil {
		return err
	}
	defer func() { _ = file.Body.Close() }()

	c.DataFromReader(http.StatusOK, file.SizeBytes, file.ContentType, file.Body, map[string]string{
		"Content-Disposition":    mime.FormatMediaType("inline", map[string]string{"filename": file.FileName}),
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	})

	return nil
}

// readFile reads the "file" form field, refusing anything over the size limit while reading.
func (rc *ResumeController) readFile(c *gin.Context) (FileUpload, httperror.AppError) {
	tooLarge := httperror.NewHTTPError(httperror.PAYLOAD_TOO_LARGE,
		fmt.Sprintf("file is larger than %d MB", rc.maxFileSizeBytes/BytesPerMB))

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, rc.maxFileSizeBytes+multipartOverhead)

	header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return FileUpload{}, tooLarge
		}
		return FileUpload{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgFileRequired)
	}

	if header.Size > rc.maxFileSizeBytes {
		return FileUpload{}, tooLarge
	}

	f, err := header.Open()
	if err != nil {
		return FileUpload{}, httperror.NewHTTPError(httperror.BAD_REQUEST, "could not read the uploaded file")
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, rc.maxFileSizeBytes+1))
	if err != nil {
		return FileUpload{}, httperror.NewHTTPError(httperror.BAD_REQUEST, "could not read the uploaded file")
	}

	if int64(len(data)) > rc.maxFileSizeBytes {
		return FileUpload{}, tooLarge
	}

	return FileUpload{FileName: header.Filename, Data: data}, nil
}

func splitTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	return strings.Split(raw, ",")
}

// @Summary Start the resume builder
// @Description The resume in use, split into sections as written (dates written one way), with the contact line from
// @Description the profile and the AI rewrites left today. Nothing is changed or stored.
// @Tags Resume builder
// @Produce json
// @Param id path string true "Resume id"
// @Success 200 {object} BuilderResponse "Starting point"
// @Failure 409 {object} map[string]interface{} "Not confirmed or not read yet"
// @Router /api/v1/resumes/{id}/builder [get]
func (rc *ResumeController) StartBuilder(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.StartBuilder(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Reword the resume with AI
// @Description Rewrites the summary and bullets and orders the skills (one AI call, counted against the daily limit).
// @Description A fact check keeps the original wording wherever the rewrite adds a number, skill or name the resume
// @Description doesn't have, and lists what it turned down. Nothing is stored.
// @Tags Resume builder
// @Produce json
// @Param id path string true "Resume id"
// @Success 200 {object} BuilderResponse "The reworded resume"
// @Failure 429 {object} map[string]interface{} "Today's rewrites are used"
// @Failure 503 {object} map[string]interface{} "The AI is busy"
// @Router /api/v1/resumes/{id}/builder/rewrite [post]
func (rc *ResumeController) RewriteForBuilder(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := rc.resumeService.RewriteForBuilder(ctx, userId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Preview the edited resume
// @Description Scores the edited resume for ATS readiness and returns the page as it will print (HTML). No AI call.
// @Tags Resume builder
// @Accept json
// @Produce json
// @Param id path string true "Resume id"
// @Param request body BuilderDocRequest true "The edited resume and template"
// @Success 200 {object} BuilderPreviewResponse "Score and page"
// @Router /api/v1/resumes/{id}/builder/preview [post]
func (rc *ResumeController) PreviewBuilder(c *gin.Context) httperror.AppError {
	return rc.builderDoc(c, func(ctx context.Context, userId string, req BuilderDocRequest) (any, httperror.AppError) {
		return rc.resumeService.PreviewBuilder(ctx, userId, c.Param("id"), req)
	})
}

// @Summary Save the built resume as a new version
// @Description Stores it as the resume's draft version (replacing an older draft) and prints it to PDF in the
// @Description background. Allowed while the resume is locked; confirm the draft to start using it.
// @Tags Resume builder
// @Accept json
// @Produce json
// @Param id path string true "Resume id"
// @Param request body BuilderDocRequest true "The edited resume and template"
// @Success 200 {object} ResumeResponse "Resume with the new draft"
// @Router /api/v1/resumes/{id}/builder/save [post]
func (rc *ResumeController) SaveBuilder(c *gin.Context) httperror.AppError {
	return rc.builderDoc(c, func(ctx context.Context, userId string, req BuilderDocRequest) (any, httperror.AppError) {
		return rc.resumeService.SaveBuilder(ctx, userId, c.Param("id"), req)
	})
}

// builderDoc binds a BuilderDocRequest for the signed-in user and answers with what run returns.
func (rc *ResumeController) builderDoc(
	c *gin.Context, run func(ctx context.Context, userId string, req BuilderDocRequest) (any, httperror.AppError),
) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	// a resume is a few KB; anything far larger is refused before it is read
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, rc.maxBuilderBytes)
	var req BuilderDocRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := run(ctx, userId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

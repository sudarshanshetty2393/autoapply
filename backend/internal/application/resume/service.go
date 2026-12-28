package resume

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

type ResumeService interface {
	ListResumes(ctx context.Context, userId string) (ResumeListResponse, httperror.AppError)
	GetResume(ctx context.Context, userId string, resumeId string) (ResumeDetailResponse, httperror.AppError)
	UploadResume(ctx context.Context, userId string, req UploadResumeRequest) (ResumeResponse, httperror.AppError)
	ReplaceFile(ctx context.Context, userId string, resumeId string, file FileUpload) (ResumeResponse, httperror.AppError)
	ConfirmResume(ctx context.Context, userId string, resumeId string) (ResumeResponse, httperror.AppError)
	UpdateResume(ctx context.Context, userId string, resumeId string, req UpdateResumeRequest) (ResumeResponse, httperror.AppError)
	ConfirmSkills(ctx context.Context, userId string, resumeId string, req ConfirmSkillsRequest) (ResumeResponse, httperror.AppError)
	DeleteResume(ctx context.Context, userId string, resumeId string) httperror.AppError
	GetFile(ctx context.Context, userId string, resumeId string, versionSelector string) (FileResult, httperror.AppError)
	ExtractText(ctx context.Context, versionId string, finalAttempt bool) httperror.AppError
	UpdateFocus(ctx context.Context, userId string, resumeId string, req UpdateFocusRequest) (ResumeResponse, httperror.AppError)
	RecheckAts(ctx context.Context, userId string, resumeId string, versionId string) (VersionResponse, httperror.AppError)
	StartBuilder(ctx context.Context, userId string, resumeId string) (BuilderResponse, httperror.AppError)
	RewriteForBuilder(ctx context.Context, userId string, resumeId string) (BuilderResponse, httperror.AppError)
	PreviewBuilder(ctx context.Context, userId string, resumeId string, req BuilderDocRequest) (BuilderPreviewResponse, httperror.AppError)
	SaveBuilder(ctx context.Context, userId string, resumeId string, req BuilderDocRequest) (ResumeResponse, httperror.AppError)
	RenderVersion(ctx context.Context, versionId string, template string, final bool) httperror.AppError
	Contact(ctx context.Context, userId string) resumedoc.Contact
	RewriteDoc(ctx context.Context, userId string, doc resumedoc.Doc, text string, wanted []string,
		known []string) (resumedoc.Doc, []resumedoc.Removed, httperror.AppError)
	RewritesLeft(ctx context.Context, userId string) (int, httperror.AppError)
	SkillDemand(ctx context.Context, userId string) ([]ats.Keyword, int, string)
	DescribeMissing(ctx context.Context) (int, httperror.AppError)
}

type resumeService struct {
	resumeRepo  repository.ResumeRepository
	versionRepo repository.ResumeVersionRepository
	userRepo    repository.UserRepository
	transactor  repository.Transactor
	fileStorage storage.FileStorage
	jobQueue    queue.JobQueue
	demand      repository.SkillDemandRepository
	searchRepo  repository.SearchProfileRepository
	profileRepo repository.ProfileRepository
	plans       plan.Gate
	printer     PDFPrinter
	extractor   pdftext.Extractor
	embedder    ResumeAI
	listener    ChangeListener
	settings    Settings
	now         func() time.Time
}

func NewResumeService(
	resumeRepo repository.ResumeRepository,
	versionRepo repository.ResumeVersionRepository,
	userRepo repository.UserRepository,
	transactor repository.Transactor,
	fileStorage storage.FileStorage,
	jobQueue queue.JobQueue,
	demand repository.SkillDemandRepository,
	searchRepo repository.SearchProfileRepository,
	profileRepo repository.ProfileRepository,
	plans plan.Gate,
	printer PDFPrinter,
	extractor pdftext.Extractor,
	embedder ResumeAI,
	listener ChangeListener,
	settings Settings,
) ResumeService {
	return &resumeService{
		resumeRepo:  resumeRepo,
		versionRepo: versionRepo,
		userRepo:    userRepo,
		transactor:  transactor,
		fileStorage: fileStorage,
		jobQueue:    jobQueue,
		demand:      demand,
		searchRepo:  searchRepo,
		profileRepo: profileRepo,
		plans:       plans,
		printer:     printer,
		extractor:   extractor,
		embedder:    embedder,
		listener:    listener,
		settings:    settings,
		now:         time.Now,
	}
}

func (s *resumeService) ListResumes(ctx context.Context, userId string) (ResumeListResponse, httperror.AppError) {
	resumes, err := s.resumeRepo.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return ResumeListResponse{}, err
	}

	ids := []string{}
	for _, r := range resumes {
		if r.CurrentVersionId != nil {
			ids = append(ids, *r.CurrentVersionId)
		}
		if r.DraftVersionId != nil {
			ids = append(ids, *r.DraftVersionId)
		}
	}

	versions, err := s.versionRepo.GetByIds(ctx, ids, nil)
	if err != nil {
		return ResumeListResponse{}, err
	}

	byId := map[string]entity.ResumeVersion{}
	for _, v := range versions {
		byId[v.ID] = v
	}

	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return ResumeListResponse{}, err
	}

	resp := ResumeListResponse{Resumes: []ResumeResponse{}, Used: len(resumes), Limit: access.Limit(featureenum.RESUMES)}
	for _, r := range resumes {
		resp.Resumes = append(resp.Resumes, s.toResponse(r, byId))
	}

	return resp, nil
}

func (s *resumeService) GetResume(ctx context.Context, userId string, resumeId string) (ResumeDetailResponse, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeDetailResponse{}, err
	}

	versions, err := s.versionRepo.GetAllByResumeId(ctx, resume.ID, nil)
	if err != nil {
		return ResumeDetailResponse{}, err
	}

	byId := map[string]entity.ResumeVersion{}
	list := make([]VersionResponse, 0, len(versions))

	for _, v := range versions {
		byId[v.ID] = v
		list = append(list, s.toVersionResponse(v))
	}

	return ResumeDetailResponse{ResumeResponse: s.toResponse(resume, byId), Versions: list}, nil
}

// GetFile opens a PDF for viewing. versionSelector is "" (version in use; the draft
// for a never-confirmed resume), "draft", or a version id.
func (s *resumeService) GetFile(
	ctx context.Context, userId string, resumeId string, versionSelector string,
) (FileResult, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return FileResult{}, err
	}

	var version *entity.ResumeVersion

	switch {
	case versionSelector == VersionDraft:
		if resume.DraftVersionId == nil {
			return FileResult{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoDraft)
		}
		version, err = s.versionRepo.GetById(ctx, *resume.DraftVersionId, nil)
	case versionSelector != "":
		version, err = s.versionRepo.GetForResume(ctx, userId, resume.ID, versionSelector, nil)
	default:
		id := resume.CurrentVersionId
		if id == nil {
			id = resume.DraftVersionId
		}
		if id != nil {
			version, err = s.versionRepo.GetById(ctx, *id, nil)
		}
	}

	if err != nil {
		return FileResult{}, err
	}

	if version == nil {
		return FileResult{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgVersionNotFound)
	}

	object, err := s.fileStorage.Get(ctx, version.StorageKey)
	if err != nil {
		return FileResult{}, err
	}

	return FileResult{Body: object.Body, SizeBytes: version.SizeBytes, FileName: version.FileName, ContentType: ContentTypePDF}, nil
}

func (s *resumeService) getResume(ctx context.Context, userId string, resumeId string) (entity.Resume, httperror.AppError) {
	resume, err := s.resumeRepo.GetById(ctx, userId, resumeId, nil)
	if err != nil {
		return entity.Resume{}, err
	}

	if resume == nil {
		return entity.Resume{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
	}

	return *resume, nil
}

func (s *resumeService) lockedError(resume entity.Resume) httperror.AppError {
	until := resume.LockedUntil.In(s.settings.Location).Format("2006-01-02 15:04 MST")
	return httperror.NewHTTPError(httperror.CONFLICT, fmt.Sprintf("this resume is locked until %s", until))
}

func (s *resumeService) lockState(resume entity.Resume) string {
	switch {
	case resume.State == resumestateenum.DRAFT:
		return LockStateDraft
	case resume.IsLocked(s.now()):
		return LockStateLocked
	default:
		return LockStateEditable
	}
}

func (s *resumeService) toResponse(r entity.Resume, versions map[string]entity.ResumeVersion) ResumeResponse {
	resp := ResumeResponse{
		Id:                r.ID,
		Name:              r.Name,
		RoleTags:          nonNil(r.RoleTags),
		Skills:            nonNil(r.Skills),
		IsDefault:         r.IsDefault,
		IsActive:          r.IsActive,
		State:             r.State,
		LockState:         s.lockState(r),
		ConfirmedAt:       r.ConfirmedAt,
		LockedUntil:       r.LockedUntil,
		SkillsConfirmedAt: r.SkillsConfirmedAt,
		ViewURL:           viewURL(r.ID),
		CreatedAt:         r.CreatedAt,
	}

	if r.CurrentVersionId != nil {
		if v, ok := versions[*r.CurrentVersionId]; ok {
			vr := s.toVersionResponse(v)
			resp.CurrentVersion = &vr
		}
	}

	if r.DraftVersionId != nil {
		if v, ok := versions[*r.DraftVersionId]; ok {
			vr := s.toVersionResponse(v)
			resp.DraftVersion = &vr
		}
	}

	return resp
}

func (s *resumeService) toVersionResponse(v entity.ResumeVersion) VersionResponse {
	return VersionResponse{
		Id:               v.ID,
		VersionNo:        v.VersionNo,
		FileName:         v.FileName,
		SizeBytes:        v.SizeBytes,
		Sha256:           v.Sha256,
		Status:           v.Status,
		ExtractionStatus: v.ExtractionStatus,
		SuggestedSkills:  nonNil(v.SuggestedSkills),
		ExtractionError:  v.ExtractionError,
		ExtractedAt:      v.ExtractedAt,
		ConfirmedAt:      v.ConfirmedAt,
		CreatedAt:        v.CreatedAt,
		ViewURL:          fmt.Sprintf("/api/v1/resumes/%s/versions/%s/view", v.ResumeId, v.ID),
		Focus:            toFocusResponse(v),
		Ats:              s.shownReport(v.Ats.Val),
	}
}

func toFocusResponse(v entity.ResumeVersion) *FocusResponse {
	if v.FocusAt == nil {
		return nil
	}

	role, summary := "", ""
	if v.FocusRole != nil {
		role = *v.FocusRole
	}
	if v.FocusSummary != nil {
		summary = *v.FocusSummary
	}

	return &FocusResponse{
		Role: role, MainStack: nonNil(v.FocusStack), Domains: nonNil(v.FocusDomains), Summary: summary,
		Edited: v.FocusEdited, ReadAt: v.FocusAt, ExperienceYears: v.FocusExperienceYears, GraduationYear: v.FocusGraduationYear,
	}
}

func viewURL(resumeId string) string {
	return fmt.Sprintf("/api/v1/resumes/%s/view", resumeId)
}

// StorageKey is where a version's PDF lives in object storage; built from ids, never from the file name.
func StorageKey(userId string, resumeId string, versionNo int, versionId string) string {
	return fmt.Sprintf("resumes/%s/%s/v%d_%s.pdf", userId, resumeId, versionNo, versionId)
}

func checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// cleanFileName keeps a readable, header-safe file name ending in .pdf.
func cleanFileName(name string) string {
	base := path.Base(strings.ReplaceAll(name, "\\", "/"))

	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, base)

	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" || cleaned == "." {
		cleaned = "resume.pdf"
	}

	if len(cleaned) > MaxFileNameLength {
		cleaned = cleaned[len(cleaned)-MaxFileNameLength:]
	}

	if !strings.HasSuffix(strings.ToLower(cleaned), ".pdf") {
		cleaned += ".pdf"
	}

	return cleaned
}

// notifyChanged asks matching to rerun; failures are logged, never returned.
func (s *resumeService) notifyChanged(ctx context.Context, userId string) {
	if s.listener == nil {
		return
	}

	if err := s.listener.ResumeChanged(ctx, userId); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not queue rematch for user %s: %s", userId, err.Message)
	}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

// shownReport is the report as the user sees it (score scaled to the ceiling, verdict), or nil.
func (s *resumeService) shownReport(r *ats.Report) *ats.Report {
	if r == nil {
		return nil
	}
	shown := r.Shown(s.settings.Ats.Scale)

	return &shown
}

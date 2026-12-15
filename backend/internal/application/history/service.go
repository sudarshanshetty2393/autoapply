package history

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type HistoryService interface {
	// Record writes the history record inside the caller's transaction.
	Record(ctx context.Context, tx *gorm.DB, in RecordInput) (entity.Application, httperror.AppError)

	ListApplications(ctx context.Context, userId string, req ListApplicationsRequest) (ApplicationListResponse, httperror.AppError)
	GetApplication(ctx context.Context, userId string, id string) (ApplicationDetailResponse, httperror.AppError)
	GetScreenshot(ctx context.Context, userId string, id string, which string) (storage.FileObject, httperror.AppError)
	ChangeStatus(ctx context.Context, userId string, id string, req ChangeStatusRequest) (ApplicationDetailResponse, httperror.AppError)
	ExportCSV(ctx context.Context, userId string, req ListApplicationsRequest) ([][]string, httperror.AppError)
	GetStats(ctx context.Context, userId string, req StatsRequest) (StatsResponse, httperror.AppError)
}

type historyService struct {
	repo     repository.Repository
	controls Controls
	files    storage.FileStorage
	settings Settings
	now      func() time.Time
}

func NewHistoryService(repo repository.Repository, controls Controls, files storage.FileStorage, settings Settings) HistoryService {
	return &historyService{
		repo:     repo,
		controls: controls,
		files:    files,
		settings: settings,
		now:      time.Now,
	}
}

func (s *historyService) Record(ctx context.Context, tx *gorm.DB, in RecordInput) (entity.Application, httperror.AppError) {
	now := s.now()
	score, reason := in.Match.Score, in.Match.Reason

	answers := in.Answers
	if answers == nil {
		answers = entity.FilledAnswers{}
	}

	application, err := s.repo.ApplicationRepository.Save(ctx, entity.Application{
		UserId:              in.Match.UserId,
		MatchId:             &in.Match.ID,
		JobId:               in.Job.ID,
		CompanyId:           in.Company.ID,
		AttemptId:           in.AttemptId,
		ResumeId:            in.Match.ResumeId,
		ResumeVersionId:     in.Match.ResumeVersionId,
		Tailored:            tailoredSent(in.Match),
		CompanyName:         in.Company.Name,
		JobTitle:            in.Job.Title,
		Locations:           strings.Join(in.Job.Locations, " | "),
		Source:              in.Job.ATS,
		ApplyURL:            in.Job.ApplyURL,
		JdSnapshot:          in.Job.JdText,
		CtcListed:           listedSalary(in.Job),
		CtcEstimateLpa:      in.Match.CtcEstimateLpa,
		CtcSource:           string(in.Match.CtcSource),
		MatchScore:          &score,
		MatchReason:         &reason,
		Tier:                in.Match.Tier,
		Answers:             answers,
		ScreenshotBeforeKey: in.ScreenshotKey,
		IsDryRun:            in.IsDryRun,
		Origin:              in.Origin,
		Status:              applicationstatusenum.APPLIED,
		StatusChangedAt:     now,
		AppliedAt:           now,
	}, tx)
	if err != nil {
		return entity.Application{}, err
	}

	note := "recorded (" + strings.ToLower(string(in.Origin)) + ")"
	if in.IsDryRun {
		note = "dry run: filled, not submitted"
	}

	if _, err := s.repo.ApplicationEventRepository.Save(ctx, entity.ApplicationEvent{
		ApplicationId: application.ID, UserId: application.UserId, ToStatus: string(applicationstatusenum.APPLIED), Note: &note,
	}, tx); err != nil {
		return entity.Application{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "application %s recorded for user %s (%s at %s, dry run %t)",
		application.ID, application.UserId, application.JobTitle, application.CompanyName, application.IsDryRun)

	return application, nil
}

func (s *historyService) ListApplications(
	ctx context.Context, userId string, req ListApplicationsRequest,
) (ApplicationListResponse, httperror.AppError) {
	filter, err := s.filterOf(ctx, userId, req)
	if err != nil {
		return ApplicationListResponse{}, err
	}

	page, size := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defaultPageSize
	}
	filter.Limit, filter.Offset = size, (page-1)*size

	rows, total, err := s.repo.ApplicationRepository.List(ctx, filter, nil)
	if err != nil {
		return ApplicationListResponse{}, err
	}

	resp := ApplicationListResponse{Applications: make([]ApplicationResponse, 0, len(rows)), Total: total, Page: page, PageSize: size}
	for _, r := range rows {
		resp.Applications = append(resp.Applications, toResponse(r.Application, r.ResumeName, r.VersionNo))
	}

	return resp, nil
}

func (s *historyService) GetApplication(ctx context.Context, userId string, id string) (ApplicationDetailResponse, httperror.AppError) {
	return s.detail(ctx, userId, id)
}

func (s *historyService) detail(ctx context.Context, userId string, id string) (ApplicationDetailResponse, httperror.AppError) {
	a, err := s.repo.ApplicationRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return ApplicationDetailResponse{}, err
	}
	if a == nil {
		return ApplicationDetailResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgApplicationNotFound)
	}

	resumeName, versionNo := deletedResume, 0
	if resume, err := s.repo.ResumeRepository.GetById(ctx, userId, a.ResumeId, nil); err != nil {
		return ApplicationDetailResponse{}, err
	} else if resume != nil {
		resumeName = resume.Name
	}
	if version, err := s.repo.ResumeVersionRepository.GetById(ctx, a.ResumeVersionId, nil); err != nil {
		return ApplicationDetailResponse{}, err
	} else if version != nil {
		versionNo = version.VersionNo
	}

	events, err := s.repo.ApplicationEventRepository.GetAllByApplicationId(ctx, userId, id, nil)
	if err != nil {
		return ApplicationDetailResponse{}, err
	}

	timeline := make([]EventResponse, 0, len(events))
	for _, e := range events {
		timeline = append(timeline, EventResponse{FromStatus: e.FromStatus, ToStatus: e.ToStatus, Note: e.Note, At: e.CreatedAt})
	}

	answers := []entity.FilledAnswer(a.Answers)
	if answers == nil {
		answers = []entity.FilledAnswer{}
	}

	var matchStatus *string
	if a.MatchId != nil {
		if m, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, *a.MatchId, nil); err != nil {
			return ApplicationDetailResponse{}, err
		} else if m != nil {
			status := string(m.Status)
			matchStatus = &status
		}
	}

	return ApplicationDetailResponse{
		ApplicationResponse: toResponse(*a, resumeName, versionNo),
		JobId:               a.JobId, MatchId: a.MatchId, MatchStatus: matchStatus, MatchReason: a.MatchReason, Tier: a.Tier,
		JdSnapshot: a.JdSnapshot,
		Answers:    answers, ConfirmationText: a.ConfirmationText,
		HasScreenshotBefore: a.ScreenshotBeforeKey != nil, HasScreenshotAfter: a.ScreenshotAfterKey != nil,
		Timeline: timeline,
	}, nil
}

func (s *historyService) GetScreenshot(
	ctx context.Context, userId string, id string, which string,
) (storage.FileObject, httperror.AppError) {
	a, err := s.repo.ApplicationRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return storage.FileObject{}, err
	}
	if a == nil {
		return storage.FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgApplicationNotFound)
	}

	var key *string
	switch which {
	case ScreenshotBefore:
		key = a.ScreenshotBeforeKey
	case ScreenshotAfter:
		key = a.ScreenshotAfterKey
	default:
		return storage.FileObject{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgUnknownScreenshot)
	}

	if key == nil {
		return storage.FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoScreenshot)
	}

	return s.files.Get(ctx, *key)
}

// ChangeStatus records a status change in the timeline; an OFFER can stop applying (auto-stop rule).
func (s *historyService) ChangeStatus(
	ctx context.Context, userId string, id string, req ChangeStatusRequest,
) (ApplicationDetailResponse, httperror.AppError) {
	to := applicationstatusenum.ApplicationStatus(req.Status)
	if len(req.Note) > s.settings.MaxNoteLength {
		return ApplicationDetailResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgNoteTooLong)
	}

	var company string
	changed := false

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		a, err := s.repo.ApplicationRepository.GetById(ctx, userId, id, tx)
		if err != nil {
			return err
		}
		if a == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgApplicationNotFound)
		}
		if a.IsDryRun {
			return httperror.NewHTTPError(httperror.CONFLICT, MsgDryRunNotSent)
		}
		if a.Status == to {
			return nil
		}

		from := string(a.Status)
		a.Status, a.StatusChangedAt = to, s.now()
		if _, err := s.repo.ApplicationRepository.Save(ctx, *a, tx); err != nil {
			return err
		}

		var note *string
		if strings.TrimSpace(req.Note) != "" {
			trimmed := strings.TrimSpace(req.Note)
			note = &trimmed
		}

		_, err = s.repo.ApplicationEventRepository.Save(ctx, entity.ApplicationEvent{
			ApplicationId: a.ID, UserId: userId, FromStatus: &from, ToStatus: string(to), Note: note,
		}, tx)
		company, changed = a.CompanyName, true

		return err
	})
	if err != nil {
		return ApplicationDetailResponse{}, err
	}

	if changed && to == applicationstatusenum.OFFER {
		if err := s.autoStopOnOffer(ctx, userId, company); err != nil {
			return ApplicationDetailResponse{}, err
		}
	}

	return s.detail(ctx, userId, id)
}

func (s *historyService) autoStopOnOffer(ctx context.Context, userId string, company string) httperror.AppError {
	controls, err := s.controls.GetOrCreate(ctx, userId)
	if err != nil || !controls.AutoStopOnOffer {
		return err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s marked an offer from %s; stopping applications", userId, company)

	return s.controls.StopWithReason(ctx, userId, fmt.Sprintf(autoStopOnOfferReason, company))
}

// filterOf turns the query into a repository filter; dates are days in the user's timezone.
func (s *historyService) filterOf(
	ctx context.Context, userId string, req ListApplicationsRequest,
) (repository.ApplicationFilter, httperror.AppError) {
	filter := repository.ApplicationFilter{
		UserId: userId, Company: strings.TrimSpace(req.Company), Status: applicationstatusenum.ApplicationStatus(req.Status),
		ResumeId: req.ResumeId,
	}

	if req.DryRun != "" {
		dryRun := req.DryRun == "true"
		filter.DryRun = &dryRun
	}

	if req.From == "" && req.To == "" {
		return filter, nil
	}

	loc, err := s.location(ctx, userId)
	if err != nil {
		return filter, err
	}

	if req.From != "" {
		from, _ := time.ParseInLocation(dateLayout, req.From, loc)
		filter.From = &from
	}
	if req.To != "" {
		to, _ := time.ParseInLocation(dateLayout, req.To, loc)
		to = to.Add(hoursPerDay * time.Hour)
		filter.To = &to
	}

	return filter, nil
}

func (s *historyService) location(ctx context.Context, userId string) (*time.Location, httperror.AppError) {
	name := s.settings.DefaultTimezone

	controls, err := s.repo.UserControlsRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}
	if controls != nil && controls.Timezone != "" {
		name = controls.Timezone
	}

	loc, loadErr := time.LoadLocation(name)
	if loadErr != nil {
		return time.UTC, nil
	}

	return loc, nil
}

func toResponse(a entity.Application, resumeName string, versionNo int) ApplicationResponse {
	return ApplicationResponse{
		Id: a.ID, Company: a.CompanyName, JobTitle: a.JobTitle, Locations: a.Locations, Source: string(a.Source), ApplyURL: a.ApplyURL,
		Status: a.Status, Origin: a.Origin, IsDryRun: a.IsDryRun, MatchScore: a.MatchScore, CtcListed: a.CtcListed,
		CtcEstimateLpa: a.CtcEstimateLpa, Resume: ResumeRef{
			Id: a.ResumeId, Name: resumeName, VersionId: a.ResumeVersionId, VersionNo: versionNo, Tailored: a.Tailored,
		},
		AppliedAt: a.AppliedAt, StatusChangedAt: a.StatusChangedAt,
	}
}

// listedSalary is the salary as the posting showed it, e.g. "INR 20-30 LPA" or "USD 150000-180000 per year".
func listedSalary(job entity.Job) *string {
	if job.SalaryMin == nil && job.SalaryMax == nil {
		return nil
	}

	currency := ""
	if job.SalaryCurrency != nil {
		currency = *job.SalaryCurrency + " "
	}

	number := func(v *float64) string {
		if v == nil {
			return "?"
		}
		if currency == "INR " && *v >= lakh {
			return fmt.Sprintf("%g LPA", *v/lakh)
		}
		return fmt.Sprintf("%.0f", *v)
	}

	text := currency + number(job.SalaryMin) + "-" + number(job.SalaryMax)
	if job.SalaryPeriod != nil {
		text += " per " + strings.ToLower(*job.SalaryPeriod)
	}

	return &text
}

func tailoredSent(m entity.UserJobMatch) bool {
	_, _, ok := m.TailoredFile()
	return ok
}

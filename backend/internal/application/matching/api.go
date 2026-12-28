package matching

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
)

const (
	defaultPageSize     = 50
	sourceUser          = "USER"
	MsgMatchNotFound    = "match not found"
	MsgNotInReview      = "only matches waiting for review can be approved"
	MsgCannotReject     = "only matches in review or in the queue can be rejected"
	MsgResumeNotUsable  = "that resume is not confirmed and active with confirmed skills"
	MsgCompanyNotFound  = "company not found"
	MsgBandMinAboveMax  = "minLpa must not be above maxLpa"
	MsgInvalidStatusArg = "status must be a comma-separated list of match statuses"
)

func (s *matchingService) ListMatches(ctx context.Context, userId string, req ListMatchesRequest) (MatchListResponse, httperror.AppError) {
	page, size := pageOf(req.Page, req.PageSize)

	statuses := []matchstatusenum.MatchStatus{}
	for _, raw := range strings.Split(req.Status, ",") {
		if raw = strings.ToUpper(strings.TrimSpace(raw)); raw == "" {
			continue
		}
		st, ok := matchstatusenum.MatchStatusEnumMap[raw]
		if !ok {
			return MatchListResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidStatusArg)
		}
		statuses = append(statuses, st)
	}

	rows, total, err := s.repo.UserJobMatchRepository.List(ctx, repository.MatchFilter{
		UserId: userId, Statuses: statuses, SearchProfileId: req.SearchProfileId, MinScore: req.MinScore, Newest: req.Sort == SortNewest,
		Limit: size, Offset: (page - 1) * size,
	}, nil)
	if err != nil {
		return MatchListResponse{}, err
	}

	jobIds := make([]string, 0, len(rows))
	for _, r := range rows {
		jobIds = append(jobIds, r.JobId)
	}
	reviews, err := s.repo.FitReviewRepository.ForJobs(ctx, userId, jobIds, nil)
	if err != nil {
		return MatchListResponse{}, err
	}

	opened, err := s.plans.Opened(ctx, userId, featureenum.MATCH_VIEWS, jobIds)
	if err != nil {
		return MatchListResponse{}, err
	}

	resp := MatchListResponse{Matches: make([]MatchResponse, 0, len(rows)), Total: total, Page: page, PageSize: size}
	for _, r := range rows {
		if hidden(r, opened) {
			resp.Matches = append(resp.Matches, lockedMatch(r))
			continue
		}
		m := toMatchResponse(r)
		m.Fit = fitResponse(reviews, r.JobId, r.ResumeVersionId)
		resp.Matches = append(resp.Matches, m)
	}

	return resp, nil
}

func (s *matchingService) GetMatch(ctx context.Context, userId string, id string) (MatchDetailResponse, httperror.AppError) {
	row, err := s.getRow(ctx, userId, id)
	if err != nil {
		return MatchDetailResponse{}, err
	}

	if matchstatusenum.Undecided(row.Status) {
		opened, err := s.plans.Opened(ctx, userId, featureenum.MATCH_VIEWS, []string{row.JobId})
		if err != nil {
			return MatchDetailResponse{}, err
		}
		if !opened.Has(row.JobId) {
			return MatchDetailResponse{MatchResponse: lockedMatch(row), ScoreBreakdown: map[string]string{}}, nil
		}
		if err := s.plans.Show(ctx, userId, featureenum.MATCH_VIEWS, row.JobId); err != nil {
			return MatchDetailResponse{}, err
		}
	}

	resp := MatchDetailResponse{MatchResponse: toMatchResponse(row), ScoreBreakdown: map[string]string(row.ScoreBreakdown)}
	reviews, err := s.repo.FitReviewRepository.ForJobs(ctx, userId, []string{row.JobId}, nil)
	if err != nil {
		return MatchDetailResponse{}, err
	}
	resp.Fit = fitResponse(reviews, row.JobId, row.ResumeVersionId)

	job, err := s.repo.JobRepository.GetById(ctx, row.JobId, nil)
	if err != nil {
		return MatchDetailResponse{}, err
	}

	if job != nil {
		mode := ""
		if job.WorkMode != nil {
			mode = *job.WorkMode
		}
		if pl := place.Read(job.Locations, mode); len(pl.Countries) > 0 && !pl.InIndia() {
			resp.Abroad = true
			resp.Sponsorship = string(place.SponsorshipText(job.JdText))
		}

		analysis, err := s.repo.JDAnalysisRepository.GetByHash(ctx, job.JdHash, nil)
		if err != nil {
			return MatchDetailResponse{}, err
		}
		if analysis != nil {
			resp.Analysis = &AnalysisResponse{
				RoleCategory: analysis.RoleCategory, MustHaveSkills: nonNil(analysis.MustHaveSkills),
				NiceToHaveSkills: nonNil(analysis.NiceToHaveSkills), Seniority: analysis.Seniority, Domain: analysis.Domain,
				ExperienceMinYears: analysis.ExperienceMinYears, ExperienceMaxYears: analysis.ExperienceMaxYears, Provider: analysis.Provider,
			}
		}
	}

	return resp, nil
}

// OpenMatch spends one of the plan's match views on a locked match and returns it in full. An opened match gets its AI
// review next, if it has none.
func (s *matchingService) OpenMatch(ctx context.Context, userId string, id string) (MatchDetailResponse, httperror.AppError) {
	row, err := s.getRow(ctx, userId, id)
	if err != nil {
		return MatchDetailResponse{}, err
	}
	if matchstatusenum.Undecided(row.Status) {
		if err := s.plans.Take(ctx, userId, featureenum.MATCH_VIEWS, row.JobId, nil); err != nil {
			return MatchDetailResponse{}, err
		}
	}
	resp, err := s.GetMatch(ctx, userId, id)
	if err == nil && resp.Fit == nil && row.Status == matchstatusenum.REVIEW && s.analyzer.HasLLM() {
		if err := s.queueReview(ctx, nil, userId, row.JobId, row.ResumeVersionId, queue.PriorityUser); err != nil {
			logger.GetLogger().WarnCtx(ctx, "could not queue a review of match %s: %s", id, err.Message)
		}
	}

	return resp, err
}

func hidden(r repository.MatchRow, opened plan.Opened) bool {
	return matchstatusenum.Undecided(r.Status) && !opened.Has(r.JobId)
}

// lockedMatch is all that is sent of a match that isn't opened: nothing that names the company or the posting.
func lockedMatch(r repository.MatchRow) MatchResponse {
	return MatchResponse{
		Id: r.ID, Status: r.Status, Locked: true, Kind: plan.KindOf(r.JobKinds, r.JobSoftware), Cities: plan.CityLabels(r.JobCities),
		MissingSkills: []string{}, CreatedAt: r.CreatedAt, Job: MatchJob{WorkMode: r.JobWorkMode},
	}
}

// ApproveMatch sends a reviewed match to the apply queue, optionally with another resume.
func (s *matchingService) ApproveMatch(
	ctx context.Context, userId string, id string, req ApproveRequest,
) (MatchResponse, httperror.AppError) {
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return MatchResponse{}, err
	}

	if match == nil {
		return MatchResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	if match.Status != matchstatusenum.REVIEW {
		return MatchResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgNotInReview)
	}
	if err := s.plans.Show(ctx, userId, featureenum.MATCH_VIEWS, match.JobId); err != nil {
		return MatchResponse{}, err
	}

	if req.ResumeId != "" && req.ResumeId != match.ResumeId {
		usable, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
		if err != nil {
			return MatchResponse{}, err
		}

		idx := slices.IndexFunc(usable, func(r entity.Resume) bool { return r.ID == req.ResumeId })
		if idx < 0 || usable[idx].CurrentVersionId == nil {
			return MatchResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgResumeNotUsable)
		}

		match.ResumeId, match.ResumeVersionId = usable[idx].ID, *usable[idx].CurrentVersionId
		reason := usable[idx].Name + ": chosen by you"
		match.ResumePick, match.ResumeReason = resumepickenum.USER, &reason
	}

	match.Status, match.ApprovedByUser = matchstatusenum.QUEUED, true
	if _, err := s.repo.UserJobMatchRepository.Save(ctx, *match, nil); err != nil {
		return MatchResponse{}, err
	}
	// approved with the user's own resume: a tailored one made for this job is not used
	if match.TailoredState != nil {
		if err := s.repo.UserJobMatchRepository.ClearTailored(ctx, userId, id, nil); err != nil {
			return MatchResponse{}, err
		}
		if match.TailoredKey != nil {
			s.deleteFiles(ctx, []string{*match.TailoredKey})
		}
	}

	logger.GetLogger().InfoCtx(ctx, "user %s approved match %s", userId, id)

	return s.reloadMatch(ctx, userId, id)
}

func (s *matchingService) RejectMatch(ctx context.Context, userId string, id string) (MatchResponse, httperror.AppError) {
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return MatchResponse{}, err
	}

	if match == nil {
		return MatchResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	reason := "rejected by you"
	ok, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, id,
		[]matchstatusenum.MatchStatus{matchstatusenum.REVIEW, matchstatusenum.QUEUED}, matchstatusenum.REJECTED, &reason, nil)
	if err != nil {
		return MatchResponse{}, err
	}

	if !ok {
		return MatchResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgCannotReject)
	}

	return s.reloadMatch(ctx, userId, id)
}

func (s *matchingService) ListSkipped(
	ctx context.Context, userId string, req ListSkippedRequest,
) (SkippedListResponse, httperror.AppError) {
	page, size := pageOf(req.Page, req.PageSize)
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return SkippedListResponse{}, err
	}

	rows, total, err := s.repo.SkippedJobRepository.List(ctx, repository.SkipFilter{
		UserId: userId, Stage: req.Stage, SearchProfileId: req.SearchProfileId, Limit: size, Offset: (page - 1) * size,
	}, nil)
	if err != nil {
		return SkippedListResponse{}, err
	}

	counts, err := s.repo.SkippedJobRepository.Counts(ctx, userId, req.SearchProfileId, time.Time{}, nil)
	if err != nil {
		return SkippedListResponse{}, err
	}

	resp := SkippedListResponse{
		Skipped: make([]SkippedResponse, 0, len(rows)), TitleCounts: make([]SkipReasonCount, 0, len(counts)),
		Locked: !access.Has(featureenum.SKIPPED_JOBS), Total: total, Page: page, PageSize: size,
	}
	if resp.Locked {
		rows = nil
	}
	for _, c := range counts {
		resp.TitleCounts = append(resp.TitleCounts, SkipReasonCount{Reason: c.Reason, Jobs: c.Jobs})
	}
	for _, r := range rows {
		resp.Skipped = append(resp.Skipped, SkippedResponse{
			JobId: r.JobId, JobTitle: r.JobTitle, Company: r.CompanyName, SearchProfileId: r.SearchProfileId,
			Stage: r.Stage, Reason: r.Reason, UpdatedAt: r.UpdatedAt,
		})
	}

	return resp, nil
}

func (s *matchingService) ListSalaryBands(ctx context.Context, userId string, companyId string) ([]SalaryBandResponse, httperror.AppError) {
	var companyIds []string
	if companyId != "" {
		companyIds = []string{companyId}
	}

	bands, err := s.repo.SalaryBandRepository.GetForCompanies(ctx, companyIds, userId, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]SalaryBandResponse, 0, len(bands))
	for _, b := range bands {
		resp = append(resp, toBandResponse(b))
	}

	return resp, nil
}

// SaveSalaryBand stores the user's own estimate; it overrides the shared band for them only.
func (s *matchingService) SaveSalaryBand(
	ctx context.Context, userId string, req SaveSalaryBandRequest,
) (SalaryBandResponse, httperror.AppError) {
	if req.MinLpa > req.MaxLpa {
		return SalaryBandResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgBandMinAboveMax)
	}

	company, err := s.repo.CompanyRepository.GetById(ctx, req.CompanyId, nil)
	if err != nil {
		return SalaryBandResponse{}, err
	}

	if company == nil {
		return SalaryBandResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgCompanyNotFound)
	}

	band := entity.SalaryBand{
		CompanyId: company.ID, Level: req.Level, MinLpa: req.MinLpa, MaxLpa: req.MaxLpa, Source: sourceUser, UserId: &userId,
	}
	band.ID = entity.NewID()

	if err := s.repo.SalaryBandRepository.Upsert(ctx, band, nil); err != nil {
		return SalaryBandResponse{}, err
	}

	if err := s.queueRematch(ctx, userId); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not queue rematch for user %s: %s", userId, err.Message)
	}

	return toBandResponse(band), nil
}

func (s *matchingService) getRow(ctx context.Context, userId string, id string) (repository.MatchRow, httperror.AppError) {
	match, err := s.repo.UserJobMatchRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return repository.MatchRow{}, err
	}

	if match == nil {
		return repository.MatchRow{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	rows, _, err := s.repo.UserJobMatchRepository.List(ctx, repository.MatchFilter{UserId: userId, Limit: 1, MatchId: id}, nil)
	if err != nil {
		return repository.MatchRow{}, err
	}

	if len(rows) == 0 {
		return repository.MatchRow{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgMatchNotFound)
	}

	return rows[0], nil
}

func (s *matchingService) reloadMatch(ctx context.Context, userId string, id string) (MatchResponse, httperror.AppError) {
	row, err := s.getRow(ctx, userId, id)
	if err != nil {
		return MatchResponse{}, err
	}
	opened, err := s.plans.Opened(ctx, userId, featureenum.MATCH_VIEWS, []string{row.JobId})
	if err != nil {
		return MatchResponse{}, err
	}
	if hidden(row, opened) {
		return lockedMatch(row), nil
	}

	return toMatchResponse(row), nil
}

func toMatchResponse(r repository.MatchRow) MatchResponse {
	return MatchResponse{
		Id: r.ID, Status: r.Status, Score: r.Score, Tier: r.Tier, Reason: r.Reason, MissingSkills: nonNil(r.MissingSkills),
		CtcEstimateLpa: r.CtcEstimateLpa, CtcSource: r.CtcSource, SearchProfileId: r.SearchProfileId, PostedAt: r.JobPostedAt,
		Job: MatchJob{
			Id: r.JobId, Title: r.JobTitle, Company: r.CompanyName, Locations: r.JobLocations, WorkMode: r.JobWorkMode, ApplyURL: r.ApplyURL,
		},
		Resume: MatchResume{
			Id: r.ResumeId, Name: r.ResumeName, VersionId: r.ResumeVersionId, VersionNo: r.VersionNo,
			Pick: r.ResumePick, Reason: r.ResumeReason,
		},
		StatusReason: r.StatusReason, CreatedAt: r.CreatedAt, Cities: []string{},
	}
}

func toBandResponse(b entity.SalaryBand) SalaryBandResponse {
	return SalaryBandResponse{
		CompanyId: b.CompanyId, Level: b.Level, MinLpa: b.MinLpa, MaxLpa: b.MaxLpa, Source: b.Source, Yours: b.UserId != nil,
	}
}

func pageOf(page int, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defaultPageSize
	}

	return page, size
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

// fitResponse is the review of the match's own resume version, if the AI has read them.
func fitResponse(reviews map[string]entity.FitReview, jobId string, versionId string) *FitResponse {
	r, ok := reviews[repository.FitKey(jobId, versionId)]
	if !ok {
		return nil
	}

	return &FitResponse{Score: r.Score, Verdict: r.Verdict, Reasons: nonNil(r.Reasons), Gaps: nonNil(r.Gaps)}
}

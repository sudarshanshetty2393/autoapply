package company

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/detectstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
)

const (
	MsgCompanyNotFound = "company not found"
	defaultPageSize    = 50
	companyJobsLimit   = 200
	maxSlugLength      = 100
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

type CompanyService interface {
	ListCompanies(ctx context.Context, userId string, req ListCompaniesRequest) (CompanyListResponse, httperror.AppError)
	GetCompany(ctx context.Context, userId string, id string) (CompanyDetailResponse, httperror.AppError)
	AddCompany(ctx context.Context, userId string, req AddCompanyRequest) (AddCompanyResponse, httperror.AppError)
	UpdateCompany(ctx context.Context, id string, req UpdateCompanyRequest) (CompanyResponse, httperror.AppError)
	SetMyApplyMode(ctx context.Context, userId string, id string, req SetApplyModeRequest) (CompanyResponse, httperror.AppError)
	// DetectCompany finds a new company's job board, sets its apply mode and queues its first crawl (detect_company job).
	DetectCompany(ctx context.Context, id string, finalAttempt bool) httperror.AppError
	// RecheckApplyModes switches companies between AUTO and MANUAL as form handlers come and go (periodic).
	RecheckApplyModes(ctx context.Context) (RecheckResult, httperror.AppError)
	QueueCrawl(ctx context.Context, id string) httperror.AppError
	QueueDueCrawls(ctx context.Context) (int, httperror.AppError)
	ReadMissingFacts(ctx context.Context) (int, httperror.AppError)
	CrawlCompany(ctx context.Context, id string, finalAttempt bool) httperror.AppError
	SeedCompany(
		ctx context.Context, name string, careersURL string, ats atsenum.ATS, boardToken string, companyType string,
	) (bool, httperror.AppError)
}

type companyService struct {
	companyRepo repository.CompanyRepository
	prefRepo    repository.UserCompanyPrefRepository
	jobRepo     repository.JobRepository
	transactor  repository.Transactor
	jobQueue    queue.JobQueue
	registry    *source.Registry
	handlers    HandlerChecker
	listener    JobListener
	plans       plan.Gate
	settings    Settings
	now         func() time.Time
}

func NewCompanyService(
	companyRepo repository.CompanyRepository,
	prefRepo repository.UserCompanyPrefRepository,
	jobRepo repository.JobRepository,
	transactor repository.Transactor,
	jobQueue queue.JobQueue,
	registry *source.Registry,
	handlers HandlerChecker,
	listener JobListener,
	plans plan.Gate,
	settings Settings,
) CompanyService {
	return &companyService{
		companyRepo: companyRepo,
		prefRepo:    prefRepo,
		jobRepo:     jobRepo,
		transactor:  transactor,
		jobQueue:    jobQueue,
		registry:    registry,
		handlers:    handlers,
		listener:    listener,
		plans:       plans,
		settings:    settings,
		now:         time.Now,
	}
}

func (s *companyService) ListCompanies(
	ctx context.Context, userId string, req ListCompaniesRequest,
) (CompanyListResponse, httperror.AppError) {
	page, size := req.Page, req.PageSize
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = defaultPageSize
	}

	companies, total, err := s.companyRepo.List(ctx, repository.CompanyFilter{
		Query: strings.TrimSpace(req.Query), ATS: req.ATS, CompanyType: req.CompanyType, Limit: size, Offset: (page - 1) * size,
	}, nil)
	if err != nil {
		return CompanyListResponse{}, err
	}

	mine, err := s.myModes(ctx, userId, companies)
	if err != nil {
		return CompanyListResponse{}, err
	}

	resp := CompanyListResponse{Companies: make([]CompanyResponse, 0, len(companies)), Total: total, Page: page, PageSize: size}
	for _, c := range companies {
		resp.Companies = append(resp.Companies, withMine(toResponse(c), mine))
	}

	return resp, nil
}

func (s *companyService) GetCompany(ctx context.Context, userId string, id string) (CompanyDetailResponse, httperror.AppError) {
	company, err := s.get(ctx, id)
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	mine, err := s.myModes(ctx, userId, []entity.Company{company})
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	jobs, err := s.jobRepo.GetOpenByCompanyId(ctx, company.ID, companyJobsLimit, nil)
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	ids := make([]string, 0, len(jobs))
	for _, j := range jobs {
		ids = append(ids, j.ID)
	}
	opened, err := s.plans.Opened(ctx, userId, featureenum.JOB_VIEWS, ids)
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	resp := CompanyDetailResponse{CompanyResponse: withMine(toResponse(company), mine), Jobs: make([]JobSummary, 0, len(jobs))}
	for _, j := range jobs {
		if !opened.Has(j.ID) { // listing it here would name a locked job's company
			resp.JobsLocked = true
			continue
		}
		resp.Jobs = append(resp.Jobs, JobSummary{
			Id: j.ID, Title: j.Title, Locations: nonNil(j.Locations), WorkMode: j.WorkMode,
			PostedAt: j.PostedAt, ApplyURL: j.ApplyURL,
		})
	}

	return resp, nil
}

// AddCompany saves the company straight away and leaves the slow part (opening the careers page to find its job
// board, spotting a sign-in wall) to a detect_company job, which then queues the first crawl. A URL that already
// names its board (boards.greenhouse.io/acme…) is matched against the directory here, so it isn't added twice.
func (s *companyService) AddCompany(ctx context.Context, userId string, req AddCompanyRequest) (AddCompanyResponse, httperror.AppError) {
	log := logger.GetLogger()
	if err := s.plans.Need(ctx, userId, featureenum.ADD_COMPANY); err != nil {
		return AddCompanyResponse{}, err
	}
	careersURL := strings.TrimSpace(req.CareersURL)

	detection, fromURL := s.registry.DetectURL(careersURL)

	existing, err := s.findExisting(ctx, careersURL, detection)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	if existing != nil {
		return AddCompanyResponse{
			Company: toResponse(*existing), DetectedFrom: detectedFrom(fromURL), Message: "company already in the directory",
		}, nil
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = guessName(detection.BoardToken, careersURL)
	}

	slug, err := s.uniqueSlug(ctx, name)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	ats := detection.ATS
	if !fromURL {
		ats = atsenum.UNKNOWN
	}

	company := entity.Company{
		Name:          name,
		Slug:          slug,
		CareersURL:    careersURL,
		ATS:           ats,
		IsActive:      true,
		CrawlStatus:   crawlstatusenum.NEVER,
		AddedByUserId: &userId,
		ApplyMode:     companyapplymodeenum.AUTO,
		DetectStatus:  detectstatusenum.PENDING,
	}
	if detection.BoardToken != "" {
		company.BoardToken = &detection.BoardToken
	}
	if req.CompanyType != "" {
		company.CompanyType = &req.CompanyType
	}

	var saved entity.Company

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		var err httperror.AppError
		if saved, err = s.companyRepo.Save(ctx, company, tx); err != nil {
			return err
		}
		return s.jobQueue.Enqueue(ctx, queue.DetectCompanyArgs{CompanyId: saved.ID}, &river.InsertOpts{
			MaxAttempts: s.settings.MaxAttempts,
			UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
		}, tx)
	})
	if err != nil {
		return AddCompanyResponse{}, err
	}

	log.InfoCtx(ctx, "user %s added company %s (%s); detecting its job board", userId, saved.Name, saved.CareersURL)

	return AddCompanyResponse{
		Company: toResponse(saved), Created: true, DetectedFrom: detectedFrom(fromURL),
		Message: "added; finding its job board now, then its jobs are collected",
	}, nil
}

func detectedFrom(fromURL bool) string {
	if fromURL {
		return "url"
	}

	return "pending"
}

func (s *companyService) UpdateCompany(ctx context.Context, id string, req UpdateCompanyRequest) (CompanyResponse, httperror.AppError) {
	company, err := s.get(ctx, id)
	if err != nil {
		return CompanyResponse{}, err
	}

	if req.Name != nil {
		company.Name = strings.TrimSpace(*req.Name)
	}
	if req.CompanyType != nil {
		company.CompanyType = req.CompanyType
	}
	if req.BoardToken != nil {
		company.BoardToken = req.BoardToken
	}
	if req.IsActive != nil {
		company.IsActive = *req.IsActive
	}

	saved, err := s.companyRepo.Save(ctx, company, nil)
	if err != nil {
		return CompanyResponse{}, err
	}

	if req.ApplyMode != nil {
		mode := companyapplymodeenum.CompanyApplyMode(*req.ApplyMode)
		var reason *applymodereasonenum.ApplyModeReason
		if mode == companyapplymodeenum.MANUAL {
			byAdmin := applymodereasonenum.SET_BY_ADMIN
			reason = &byAdmin
		}
		if err := s.companyRepo.SetApplyMode(ctx, saved.ID, mode, reason, nil); err != nil {
			return CompanyResponse{}, err
		}
		if saved, err = s.get(ctx, saved.ID); err != nil {
			return CompanyResponse{}, err
		}
	}

	return toResponse(saved), nil
}

// QueueCrawl asks the worker to crawl this company now (deduplicated while queued).
func (s *companyService) QueueCrawl(ctx context.Context, id string) httperror.AppError {
	return s.queueCrawlAt(ctx, id, time.Time{})
}

// queueCrawlAt queues a crawl to start at at (now when zero); a crawl already waiting is not queued again.
func (s *companyService) queueCrawlAt(ctx context.Context, id string, at time.Time) httperror.AppError {
	return s.jobQueue.Enqueue(ctx, queue.CrawlCompanyArgs{CompanyId: id}, &river.InsertOpts{
		MaxAttempts: s.settings.MaxAttempts,
		ScheduledAt: at,
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
	}, nil)
}

// QueueDueCrawls queues companies whose last check is older than the crawl interval. Companies on a paced board
// (Workday) wait PacedInterval instead, and start PacedSpacing apart. A company whose checks keep failing waits longer.
func (s *companyService) QueueDueCrawls(ctx context.Context) (int, httperror.AppError) {
	now := s.now()

	due, err := s.companyRepo.GetDueForCrawl(ctx, now.Add(-s.settings.Interval), s.settings.DueBatchSize, nil)
	if err != nil {
		return 0, err
	}

	queued, paced := 0, 0
	for _, c := range due {
		// a site that turns crawlers away is only looked at again now and then
		if c.CrawlStatus == crawlstatusenum.BLOCKED && c.LastCheckedAt != nil &&
			c.LastCheckedAt.After(now.Add(-s.settings.BlockedInterval)) {
			continue
		}
		at, isPaced := time.Time{}, slices.Contains(s.settings.PacedATS, c.ATS)
		interval := s.settings.Interval
		if isPaced {
			interval = s.settings.PacedInterval
		}
		if c.LastCheckedAt != nil && c.LastCheckedAt.After(now.Add(-s.failedInterval(interval, c.ConsecutiveFailures))) {
			continue
		}
		if isPaced {
			at = now.Add(time.Duration(paced) * s.settings.PacedSpacing)
			paced++
		}

		if err := s.queueCrawlAt(ctx, c.ID, at); err != nil {
			return 0, err
		}
		queued++
	}

	if queued > 0 {
		logger.GetLogger().InfoCtx(ctx, "queued crawls for %d companies (%d spaced out)", queued, paced)
	}

	return queued, nil
}

// failedInterval doubles the time to the next check with each failed one after the first, up to FailedMaxInterval,
// so sites that keep refusing are asked less and less.
func (s *companyService) failedInterval(interval time.Duration, failures int) time.Duration {
	for ; failures > 1 && interval < s.settings.FailedMaxInterval; failures-- {
		interval = min(interval*2, s.settings.FailedMaxInterval) //nolint:mnd // doubles
	}

	return interval
}

// SeedCompany adds a company from the seed file unless the same board is already listed.
func (s *companyService) SeedCompany(
	ctx context.Context, name string, careersURL string, ats atsenum.ATS, boardToken string, companyType string,
) (bool, httperror.AppError) {
	existing, err := s.companyRepo.GetByBoard(ctx, ats, boardToken, nil)
	if err != nil || existing != nil {
		return false, err
	}

	slug, err := s.uniqueSlug(ctx, name)
	if err != nil {
		return false, err
	}

	company := entity.Company{
		Name: name, Slug: slug, CareersURL: careersURL, ATS: ats, BoardToken: &boardToken,
		IsActive: true, CrawlStatus: crawlstatusenum.NEVER, DetectStatus: detectstatusenum.DONE,
	}
	if companyType != "" {
		company.CompanyType = &companyType
	}

	saved, err := s.companyRepo.Save(ctx, company, nil)
	if err != nil {
		return false, err
	}

	// boards the bot can't fill forms on start as MANUAL: their jobs go to the Manual apply list
	if mode, reason := s.modeFor(saved.ATS, false); mode == companyapplymodeenum.MANUAL {
		if err := s.companyRepo.SetApplyMode(ctx, saved.ID, mode, reason, nil); err != nil {
			return false, err
		}
	}

	return true, nil
}

func (s *companyService) findExisting(ctx context.Context, careersURL string, d source.Detection) (*entity.Company, httperror.AppError) {
	if d.BoardToken != "" {
		existing, err := s.companyRepo.GetByBoard(ctx, d.ATS, d.BoardToken, nil)
		if err != nil || existing != nil {
			return existing, err
		}
	}

	return s.companyRepo.GetByCareersURL(ctx, careersURL, nil)
}

func (s *companyService) uniqueSlug(ctx context.Context, name string) (string, httperror.AppError) {
	base := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if base == "" {
		base = "company"
	}
	if len(base) > maxSlugLength {
		base = base[:maxSlugLength]
	}

	slug := base
	for i := 2; ; i++ {
		exists, err := s.companyRepo.SlugExists(ctx, slug, nil)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

func (s *companyService) get(ctx context.Context, id string) (entity.Company, httperror.AppError) {
	company, err := s.companyRepo.GetById(ctx, id, nil)
	if err != nil {
		return entity.Company{}, err
	}

	if company == nil {
		return entity.Company{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgCompanyNotFound)
	}

	return *company, nil
}

// guessName makes a readable name from the board token ("acme-labs" → "Acme Labs") or the host.
func guessName(boardToken string, careersURL string) string {
	base := boardToken
	if base == "" {
		if u, err := url.Parse(careersURL); err == nil {
			parts := strings.Split(strings.TrimPrefix(u.Hostname(), "www."), ".")
			base = parts[0]
		}
	}

	words := strings.FieldsFunc(base, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}

	if len(words) == 0 {
		return "Company"
	}

	return strings.Join(words, " ")
}

func crawlable(c entity.Company) bool {
	return c.BoardToken != nil && slices.Contains(atsenum.Crawlable, c.ATS)
}

func toResponse(c entity.Company) CompanyResponse {
	return CompanyResponse{
		Id: c.ID, Name: c.Name, Slug: c.Slug, CareersURL: c.CareersURL, ATS: c.ATS, BoardToken: c.BoardToken,
		CompanyType: c.CompanyType, IsActive: c.IsActive, Crawlable: crawlable(c), CrawlStatus: c.CrawlStatus,
		OpenJobs: c.OpenJobs, LastCheckedAt: c.LastCheckedAt, LastSuccessAt: c.LastSuccessAt, LastError: c.LastError,
		ApplyMode: c.ApplyMode, ApplyModeReason: c.ApplyModeReason, DetectStatus: c.DetectStatus,
	}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

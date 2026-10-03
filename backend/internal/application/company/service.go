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

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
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
	ListCompanies(ctx context.Context, req ListCompaniesRequest) (CompanyListResponse, httperror.AppError)
	GetCompany(ctx context.Context, id string) (CompanyDetailResponse, httperror.AppError)
	AddCompany(ctx context.Context, userId string, req AddCompanyRequest) (AddCompanyResponse, httperror.AppError)
	UpdateCompany(ctx context.Context, id string, req UpdateCompanyRequest) (CompanyResponse, httperror.AppError)
	QueueCrawl(ctx context.Context, id string) httperror.AppError
	QueueDueCrawls(ctx context.Context) (int, httperror.AppError)
	CrawlCompany(ctx context.Context, id string, finalAttempt bool) httperror.AppError
	SeedCompany(
		ctx context.Context, name string, careersURL string, ats atsenum.ATS, boardToken string, companyType string,
	) (bool, httperror.AppError)
}

type companyService struct {
	companyRepo repository.CompanyRepository
	jobRepo     repository.JobRepository
	transactor  repository.Transactor
	jobQueue    queue.JobQueue
	registry    *source.Registry
	listener    JobListener
	settings    Settings
	now         func() time.Time
}

func NewCompanyService(
	companyRepo repository.CompanyRepository,
	jobRepo repository.JobRepository,
	transactor repository.Transactor,
	jobQueue queue.JobQueue,
	registry *source.Registry,
	listener JobListener,
	settings Settings,
) CompanyService {
	return &companyService{
		companyRepo: companyRepo,
		jobRepo:     jobRepo,
		transactor:  transactor,
		jobQueue:    jobQueue,
		registry:    registry,
		listener:    listener,
		settings:    settings,
		now:         time.Now,
	}
}

func (s *companyService) ListCompanies(ctx context.Context, req ListCompaniesRequest) (CompanyListResponse, httperror.AppError) {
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

	resp := CompanyListResponse{Companies: make([]CompanyResponse, 0, len(companies)), Total: total, Page: page, PageSize: size}
	for _, c := range companies {
		resp.Companies = append(resp.Companies, toResponse(c))
	}

	return resp, nil
}

func (s *companyService) GetCompany(ctx context.Context, id string) (CompanyDetailResponse, httperror.AppError) {
	company, err := s.get(ctx, id)
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	jobs, err := s.jobRepo.GetOpenByCompanyId(ctx, company.ID, companyJobsLimit, nil)
	if err != nil {
		return CompanyDetailResponse{}, err
	}

	resp := CompanyDetailResponse{CompanyResponse: toResponse(company), Jobs: make([]JobSummary, 0, len(jobs))}
	for _, j := range jobs {
		resp.Jobs = append(resp.Jobs, JobSummary{
			Id: j.ID, Title: j.Title, Locations: nonNil(j.Locations), WorkMode: j.WorkMode,
			PostedAt: j.PostedAt, ApplyURL: j.ApplyURL,
		})
	}

	return resp, nil
}

// AddCompany detects the ATS behind a careers URL, adds the company (or returns the
// existing one) and queues a crawl when the ATS has an adapter.
func (s *companyService) AddCompany(ctx context.Context, userId string, req AddCompanyRequest) (AddCompanyResponse, httperror.AppError) {
	log := logger.GetLogger()
	careersURL := strings.TrimSpace(req.CareersURL)

	detection, detectedFrom, err := s.detect(ctx, careersURL)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	existing, err := s.findExisting(ctx, careersURL, detection)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	if existing != nil {
		return AddCompanyResponse{Company: toResponse(*existing), DetectedFrom: detectedFrom, Message: "company already in the directory"}, nil
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = guessName(detection.BoardToken, careersURL)
	}

	slug, err := s.uniqueSlug(ctx, name)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	company := entity.Company{
		Name:          name,
		Slug:          slug,
		CareersURL:    careersURL,
		ATS:           detection.ATS,
		IsActive:      true,
		CrawlStatus:   crawlstatusenum.NEVER,
		AddedByUserId: &userId,
	}
	if detection.BoardToken != "" {
		company.BoardToken = &detection.BoardToken
	}
	if req.CompanyType != "" {
		company.CompanyType = &req.CompanyType
	}

	saved, err := s.companyRepo.Save(ctx, company, nil)
	if err != nil {
		return AddCompanyResponse{}, err
	}

	resp := AddCompanyResponse{Company: toResponse(saved), Created: true, DetectedFrom: detectedFrom}

	if crawlable(saved) {
		if err := s.QueueCrawl(ctx, saved.ID); err != nil {
			return AddCompanyResponse{}, err
		}
		resp.CrawlQueued = true
		resp.Message = fmt.Sprintf("added; %s board %q will be crawled shortly", saved.ATS, detection.BoardToken)
	} else {
		resp.Message = fmt.Sprintf("added; %s boards are not crawled yet (planned for a later phase)", saved.ATS)
	}

	log.InfoCtx(ctx, "user %s added company %s (%s)", userId, saved.Name, saved.ATS)

	return resp, nil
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

	return toResponse(saved), nil
}

// QueueCrawl asks the worker to crawl this company now (deduplicated while queued).
func (s *companyService) QueueCrawl(ctx context.Context, id string) httperror.AppError {
	return s.jobQueue.Enqueue(ctx, queue.CrawlCompanyArgs{CompanyId: id}, &river.InsertOpts{
		MaxAttempts: s.settings.MaxAttempts,
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: pendingStates()},
	}, nil)
}

// QueueDueCrawls queues companies whose last check is older than the crawl interval.
func (s *companyService) QueueDueCrawls(ctx context.Context) (int, httperror.AppError) {
	due, err := s.companyRepo.GetDueForCrawl(ctx, s.now().Add(-s.settings.Interval), s.settings.DueBatchSize, nil)
	if err != nil {
		return 0, err
	}

	for _, c := range due {
		if err := s.QueueCrawl(ctx, c.ID); err != nil {
			return 0, err
		}
	}

	if len(due) > 0 {
		logger.GetLogger().InfoCtx(ctx, "queued crawls for %d companies", len(due))
	}

	return len(due), nil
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
		IsActive: true, CrawlStatus: crawlstatusenum.NEVER,
	}
	if companyType != "" {
		company.CompanyType = &companyType
	}

	_, err = s.companyRepo.Save(ctx, company, nil)

	return err == nil, err
}

func (s *companyService) detect(ctx context.Context, careersURL string) (source.Detection, string, httperror.AppError) {
	if d, ok := s.registry.DetectURL(careersURL); ok {
		return d, "url", nil
	}

	detectCtx, cancel := context.WithTimeout(ctx, s.settings.DetectTimeout)
	defer cancel()

	d, err := s.registry.Detect(detectCtx, careersURL)
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not read careers page %s: %v", careersURL, err)
		return source.Detection{}, "", httperror.NewHTTPError(httperror.BAD_REQUEST,
			"could not open that careers page; check the URL and try again")
	}

	return d, "page", nil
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
	}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

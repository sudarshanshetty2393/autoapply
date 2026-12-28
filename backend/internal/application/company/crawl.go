package company

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/riverqueue/river/rivertype"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
)

const maxErrorLength = 500

// CrawlCompany fetches the company's board and syncs the jobs table: new jobs are
// inserted, changed ones updated, vanished ones closed. New and changed jobs are
// handed to the listener (JD analysis). An error asks River to retry.
func (s *companyService) CrawlCompany(ctx context.Context, id string, finalAttempt bool) httperror.AppError {
	log := logger.GetLogger()

	company, err := s.companyRepo.GetById(ctx, id, nil)
	if err != nil {
		return err
	}

	if company == nil || !company.IsActive {
		return nil
	}

	src, ok := s.registry.Get(company.ATS)
	if !ok || company.BoardToken == nil {
		return s.markCrawl(ctx, *company, crawlstatusenum.UNSUPPORTED, "no job adapter for "+string(company.ATS)+" yet")
	}

	existing, err := s.jobRepo.GetAllByCompanyId(ctx, company.ID, nil)
	if err != nil {
		return err
	}

	var (
		records  []source.JobRecord
		fetchErr error
	)
	if incremental, ok := src.(source.IncrementalSource); ok {
		known := make(map[string]bool, len(existing))
		for _, j := range existing {
			known[j.ExternalId] = true
		}
		records, fetchErr = incremental.FetchJobsKnowing(ctx, *company, known)
	} else {
		records, fetchErr = src.FetchJobs(ctx, *company)
	}
	// a list read in part is saved like a whole one, except that unseen jobs stay open
	partial := errors.Is(fetchErr, source.ErrPartialList)
	if partial {
		log.InfoCtx(ctx, "crawl of %s: %v", company.Name, fetchErr)
		fetchErr = nil
	}
	if fetchErr != nil {
		return s.crawlFailed(ctx, *company, fetchErr, finalAttempt)
	}

	if len(records) > s.settings.MaxJobsPerCompany {
		records = records[:s.settings.MaxJobsPerCompany]
	}

	result, err := s.syncJobs(ctx, *company, records, existing, partial)
	if err != nil {
		return err
	}

	log.InfoCtx(ctx, "crawled %s: %d new, %d changed, %d unchanged, %d closed",
		company.Name, result.New, result.Changed, result.Unchanged, result.Closed)

	return nil
}

// crawlFailed notes why a crawl failed. An error asks River to retry; nil leaves the company to its next check, which is
// soon enough for a site that is busy or took all the time.
func (s *companyService) crawlFailed(
	ctx context.Context, company entity.Company, fetchErr error, finalAttempt bool,
) httperror.AppError {
	status := crawlstatusenum.FAILED
	if errors.Is(fetchErr, source.ErrChallenged) {
		status = crawlstatusenum.BLOCKED
	}

	permanent := errors.Is(fetchErr, source.ErrNotFound) || errors.Is(fetchErr, source.ErrRobotsDisallowed) ||
		errors.Is(fetchErr, source.ErrChallenged)
	outOfTime := errors.Is(fetchErr, source.ErrNoTime) || ctx.Err() != nil
	giveUp := permanent || finalAttempt || outOfTime || source.IsBusy(fetchErr)

	if giveUp && status == crawlstatusenum.FAILED {
		company.ConsecutiveFailures++
	}
	if err := s.markCrawl(ctx, company, status, fetchErr.Error()); err != nil {
		return err
	}
	if !giveUp {
		return httperror.NewHTTPError(httperror.BAD_GATEWAY, fetchErr.Error())
	}

	logger.GetLogger().WarnCtx(ctx, "crawl of %s failed: %v", company.Name, fetchErr)

	return nil
}

// classify splits fetched records into new, changed and unchanged jobs.
func classify(
	company entity.Company, records []source.JobRecord, byExternal map[string]entity.Job, now time.Time,
) (newJobs []entity.Job, changed []entity.Job, unchangedIds []string, seen map[string]bool, kept map[string]bool) {
	seen, kept = map[string]bool{}, map[string]bool{}

	for _, r := range records {
		if r.ExternalId == "" || seen[r.ExternalId] {
			continue
		}
		seen[r.ExternalId] = true

		job := toJob(company, r, now)
		old, found := byExternal[r.ExternalId]

		if r.KeepStoredDetails {
			if !found {
				continue // nothing stored to keep: the adapter reads this job's page on a later crawl
			}
			keepStoredDetails(&job, old)
			kept[old.ID] = true
		}

		switch {
		case !found:
			job.ID, job.JobFacts = entity.NewID(), ReadFacts(job)
			newJobs = append(newJobs, job)
		case old.JdHash != job.JdHash || old.Status != jobstatusenum.OPEN || old.Title != job.Title:
			job.ID, job.FirstSeenAt = old.ID, old.FirstSeenAt
			if !kept[old.ID] { // a kept job takes its stored facts (fillKept)
				job.JobFacts = ReadFacts(job)
			}
			changed = append(changed, job)
		default:
			unchangedIds = append(unchangedIds, old.ID)
		}
	}

	return newJobs, changed, unchangedIds, seen, kept
}

// keepStoredDetails copies what the adapter didn't read again from the stored job, so it doesn't count as changed.
// The crawl compares against a few columns only; a kept job that is saved gets its full row first (fillKept).
func keepStoredDetails(job *entity.Job, old entity.Job) {
	job.Locations, job.JdText, job.JdHash, job.JdTrimmed = old.Locations, old.JdText, old.JdHash, old.JdTrimmed
	job.Department, job.WorkMode, job.ExperienceText = old.Department, old.WorkMode, old.ExperienceText
	job.SalaryMin, job.SalaryMax, job.SalaryCurrency, job.SalaryPeriod = old.SalaryMin, old.SalaryMax, old.SalaryCurrency, old.SalaryPeriod
	job.DedupHash, job.JobFacts = old.DedupHash, old.JobFacts
	if job.PostedAt == nil {
		job.PostedAt = old.PostedAt
	}
	if job.Title == "" { // a sitemap lists only links
		job.Title = old.Title
	}
}

func (s *companyService) syncJobs(
	ctx context.Context, company entity.Company, records []source.JobRecord, existing []entity.Job, partial bool,
) (CrawlResult, httperror.AppError) {
	byExternal := map[string]entity.Job{}
	for _, j := range existing {
		byExternal[j.ExternalId] = j
	}

	now := s.now()
	result := CrawlResult{}
	newJobs, changed, unchangedIds, seen, kept := classify(company, records, byExternal, now)

	if err := s.fillKept(ctx, changed, kept); err != nil {
		return CrawlResult{}, err
	}

	var closeIds []string
	stillOpen := len(seen)
	for _, j := range existing {
		if seen[j.ExternalId] || j.Status != jobstatusenum.OPEN {
			continue
		}
		// not on a list read in part: open until it has been missing for UnseenKeep
		if partial && now.Sub(j.LastSeenAt) < s.settings.UnseenKeep {
			stillOpen++
			continue
		}
		closeIds = append(closeIds, j.ID)
	}

	result.New, result.Changed, result.Unchanged, result.Closed = len(newJobs), len(changed), len(unchangedIds), len(closeIds)

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.jobRepo.CreateMany(ctx, newJobs, tx); err != nil {
			return err
		}
		for _, j := range changed {
			if _, err := s.jobRepo.Save(ctx, j, tx); err != nil {
				return err
			}
		}
		if err := s.jobRepo.TouchSeen(ctx, unchangedIds, now, tx); err != nil {
			return err
		}
		if err := s.jobRepo.CloseByIds(ctx, closeIds, now, tx); err != nil {
			return err
		}
		if s.listener != nil && len(closeIds) > 0 {
			if err := s.listener.JobsClosed(ctx, closeIds, tx); err != nil {
				return err
			}
		}

		company.CrawlStatus = crawlstatusenum.OK
		company.LastCheckedAt, company.LastSuccessAt = &now, &now
		company.LastError = nil
		company.ConsecutiveFailures = 0
		company.OpenJobs = stillOpen

		if _, err := s.companyRepo.Save(ctx, company, tx); err != nil {
			return err
		}

		return s.notify(ctx, newJobs, changed, tx)
	})

	return result, err
}

// fillKept: a kept job that still has to be saved (its title changed, or it reopened) takes its stored
// description, locations and the rest from its full row, so saving it doesn't blank them.
func (s *companyService) fillKept(ctx context.Context, changed []entity.Job, kept map[string]bool) httperror.AppError {
	ids := []string{}
	for _, j := range changed {
		if kept[j.ID] {
			ids = append(ids, j.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	full, err := s.jobRepo.GetByIds(ctx, ids, nil)
	if err != nil {
		return err
	}

	byId := make(map[string]entity.Job, len(full))
	for _, j := range full {
		byId[j.ID] = j
	}
	for i := range changed {
		if stored, ok := byId[changed[i].ID]; ok && kept[changed[i].ID] {
			keepStoredDetails(&changed[i], stored)
			changed[i].JobFacts = ReadFacts(changed[i]) // its title may be new
		}
	}

	return nil
}

func (s *companyService) notify(ctx context.Context, newJobs []entity.Job, changed []entity.Job, tx *gorm.DB) httperror.AppError {
	if s.listener == nil || len(newJobs)+len(changed) == 0 {
		return nil
	}

	ids := make([]string, 0, len(newJobs)+len(changed))
	for _, j := range newJobs {
		ids = append(ids, j.ID)
	}
	for _, j := range changed {
		ids = append(ids, j.ID)
	}

	return s.listener.JobsChanged(ctx, ids, tx)
}

// markTimeout: noting how a crawl ended gets its own time, since the crawl may have used all of its own.
const markTimeout = 15 * time.Second

func (s *companyService) markCrawl(
	ctx context.Context, company entity.Company, status crawlstatusenum.CrawlStatus, reason string,
) httperror.AppError {
	now := s.now()

	if len(reason) > maxErrorLength {
		reason = reason[:maxErrorLength]
	}

	company.CrawlStatus = status
	company.LastCheckedAt = &now
	company.LastError = &reason

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), markTimeout)
	defer cancel()

	_, err := s.companyRepo.Save(ctx, company, nil)

	return err
}

func toJob(company entity.Company, r source.JobRecord, now time.Time) entity.Job {
	job := entity.Job{
		CompanyId:  company.ID,
		Source:     company.ATS,
		ExternalId: r.ExternalId,
		Title:      strings.TrimSpace(r.Title),
		Locations:  r.Locations,
		PostedAt:   r.PostedAt,
		// stored without filler; the hash stays on the text as published, so it still tells real changes
		JdText:      source.StripFiller(r.JdText),
		JdHash:      source.Hash(r.JdText),
		JdTrimmed:   true,
		ApplyURL:    r.ApplyURL,
		ATS:         company.ATS,
		DedupHash:   source.DedupKey(company.ID, r.Title, r.Locations),
		Status:      jobstatusenum.OPEN,
		FirstSeenAt: now,
		LastSeenAt:  now,
		SalaryMin:   r.SalaryMin,
		SalaryMax:   r.SalaryMax,
	}

	setOptional(&job.Department, r.Department)
	setOptional(&job.WorkMode, r.WorkMode)
	setOptional(&job.ExperienceText, r.ExperienceText)
	if len(r.SalaryCurrency) == 3 { //nolint:mnd // a currency code
		setOptional(&job.SalaryCurrency, r.SalaryCurrency)
	}
	setOptional(&job.SalaryPeriod, source.SalaryPeriod(r.SalaryPeriod))

	return job
}

func setOptional(target **string, value string) {
	if value != "" {
		v := value
		*target = &v
	}
}

// pendingStates: a crawl is not queued again while one is waiting or running.
func pendingStates() []rivertype.JobState {
	return []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}
}

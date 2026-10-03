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

	records, fetchErr := src.FetchJobs(ctx, *company)
	if fetchErr != nil {
		permanent := errors.Is(fetchErr, source.ErrNotFound) || errors.Is(fetchErr, source.ErrRobotsDisallowed)
		if markErr := s.markCrawl(ctx, *company, crawlstatusenum.FAILED, fetchErr.Error()); markErr != nil {
			return markErr
		}
		if permanent || finalAttempt {
			log.WarnCtx(ctx, "crawl of %s failed: %v", company.Name, fetchErr)
			return nil
		}
		return httperror.NewHTTPError(httperror.BAD_GATEWAY, fetchErr.Error())
	}

	if len(records) > s.settings.MaxJobsPerCompany {
		records = records[:s.settings.MaxJobsPerCompany]
	}

	result, err := s.syncJobs(ctx, *company, records)
	if err != nil {
		return err
	}

	log.InfoCtx(ctx, "crawled %s: %d new, %d changed, %d unchanged, %d closed",
		company.Name, result.New, result.Changed, result.Unchanged, result.Closed)

	return nil
}

// classify splits fetched records into new, changed and unchanged jobs.
func classify(
	company entity.Company, records []source.JobRecord, byExternal map[string]entity.Job, now time.Time,
) (newJobs []entity.Job, changed []entity.Job, unchangedIds []string, seen map[string]bool) {
	seen = map[string]bool{}

	for _, r := range records {
		if r.ExternalId == "" || seen[r.ExternalId] {
			continue
		}
		seen[r.ExternalId] = true

		job := toJob(company, r, now)
		old, found := byExternal[r.ExternalId]

		switch {
		case !found:
			job.ID = entity.NewID()
			newJobs = append(newJobs, job)
		case old.JdHash != job.JdHash || old.Status != jobstatusenum.OPEN || old.Title != job.Title:
			job.ID, job.FirstSeenAt = old.ID, old.FirstSeenAt
			changed = append(changed, job)
		default:
			unchangedIds = append(unchangedIds, old.ID)
		}
	}

	return newJobs, changed, unchangedIds, seen
}

func (s *companyService) syncJobs(
	ctx context.Context, company entity.Company, records []source.JobRecord,
) (CrawlResult, httperror.AppError) {
	existing, err := s.jobRepo.GetAllByCompanyId(ctx, company.ID, nil)
	if err != nil {
		return CrawlResult{}, err
	}

	byExternal := map[string]entity.Job{}
	for _, j := range existing {
		byExternal[j.ExternalId] = j
	}

	now := s.now()
	result := CrawlResult{}
	newJobs, changed, unchangedIds, seen := classify(company, records, byExternal, now)

	var closeIds []string
	for _, j := range existing {
		if !seen[j.ExternalId] && j.Status == jobstatusenum.OPEN {
			closeIds = append(closeIds, j.ID)
		}
	}

	result.New, result.Changed, result.Unchanged, result.Closed = len(newJobs), len(changed), len(unchangedIds), len(closeIds)

	err = s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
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
		company.OpenJobs = len(seen)

		if _, err := s.companyRepo.Save(ctx, company, tx); err != nil {
			return err
		}

		return s.notify(ctx, newJobs, changed, tx)
	})

	return result, err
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
	if status == crawlstatusenum.FAILED {
		company.ConsecutiveFailures++
	}

	_, err := s.companyRepo.Save(ctx, company, nil)

	return err
}

func toJob(company entity.Company, r source.JobRecord, now time.Time) entity.Job {
	job := entity.Job{
		CompanyId:   company.ID,
		Source:      company.ATS,
		ExternalId:  r.ExternalId,
		Title:       strings.TrimSpace(r.Title),
		Locations:   r.Locations,
		PostedAt:    r.PostedAt,
		JdText:      r.JdText,
		JdHash:      source.Hash(r.JdText),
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
	setOptional(&job.SalaryCurrency, r.SalaryCurrency)
	setOptional(&job.SalaryPeriod, r.SalaryPeriod)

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

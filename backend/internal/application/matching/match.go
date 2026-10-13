package matching

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

const breakdownFormat = "%.2f"

// MatchJobs runs the filter pipeline for a batch of jobs against every enabled
// search profile (or only onlyUserId's) and writes matches and skip records.
func (s *matchingService) MatchJobs(ctx context.Context, jobIds []string, onlyUserId string) httperror.AppError {
	candidates, err := s.loadCandidates(ctx, jobIds)
	if err != nil || len(candidates) == 0 {
		return err
	}

	profiles, err := s.repo.SearchProfileRepository.GetAllEnabled(ctx, nil)
	if err != nil {
		return err
	}

	byUser := map[string][]entity.SearchProfile{}
	for _, p := range profiles {
		if onlyUserId == "" || p.UserId == onlyUserId {
			byUser[p.UserId] = append(byUser[p.UserId], p)
		}
	}

	needAnalysis := map[string]bool{}

	for userId, userProfiles := range byUser {
		if err := s.matchForUser(ctx, userId, userProfiles, candidates, needAnalysis); err != nil {
			return err
		}
	}

	// a match for one user is someone's settings change: their job reads go ahead of the crawl backlog
	priority := queue.PriorityBackground
	if onlyUserId != "" {
		priority = queue.PriorityUser
	}

	return s.queueAnalyses(ctx, candidates, needAnalysis, priority)
}

func (s *matchingService) loadCandidates(ctx context.Context, jobIds []string) ([]*Candidate, httperror.AppError) {
	jobs, err := s.repo.JobRepository.GetByIds(ctx, jobIds, nil)
	if err != nil {
		return nil, err
	}

	companyIds, hashes := []string{}, []string{}
	open := jobs[:0]
	for _, j := range jobs {
		if j.Status == jobstatusenum.OPEN {
			open = append(open, j)
			companyIds = append(companyIds, j.CompanyId)
			hashes = append(hashes, j.JdHash)
		}
	}

	companies, err := s.repo.CompanyRepository.GetByIds(ctx, companyIds, nil)
	if err != nil {
		return nil, err
	}

	companyById := map[string]entity.Company{}
	for _, c := range companies {
		companyById[c.ID] = c
	}

	analyses, err := s.repo.JDAnalysisRepository.GetByHashes(ctx, hashes, true, nil)
	if err != nil {
		return nil, err
	}

	candidates := make([]*Candidate, 0, len(open))
	for _, j := range open {
		company, ok := companyById[j.CompanyId]
		if !ok {
			continue
		}

		c := &Candidate{Job: j, Company: company}
		if a, ok := analyses[j.JdHash]; ok {
			analysis := a
			c.Analysis = &analysis
			if a.Embedding != nil {
				c.JdEmbedding = a.Embedding.Slice()
			}
		}
		candidates = append(candidates, c)
	}

	return candidates, nil
}

// matchForUser evaluates every job for one user and writes the results in one transaction.
func (s *matchingService) matchForUser(
	ctx context.Context, userId string, profiles []entity.SearchProfile, candidates []*Candidate, needAnalysis map[string]bool,
) httperror.AppError {
	jobIds := make([]string, 0, len(candidates))
	for _, c := range candidates {
		jobIds = append(jobIds, c.Job.ID)
	}

	user, err := s.loadUser(ctx, userId, candidates, jobIds)
	if err != nil {
		return err
	}

	existing, err := s.repo.UserJobMatchRepository.GetByUserJobs(ctx, userId, jobIds, nil)
	if err != nil {
		return err
	}

	now := s.now()
	created, removed := 0, 0

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		var skips []entity.SkippedJob

		for _, c := range candidates {
			prior, hasPrior := existing[c.Job.ID]
			if hasPrior && slices.Contains(matchstatusenum.Locked, prior.Status) {
				continue
			}

			best, bestProfile, jobSkips, wantsAnalysis := s.bestOutcome(c, profiles, user, now, userId)
			skips = append(skips, jobSkips...)
			if wantsAnalysis {
				needAnalysis[c.Job.ID] = true
			}

			switch {
			case best != nil:
				if err := s.saveMatch(ctx, tx, c, *best, bestProfile, userId, prior, hasPrior); err != nil {
					return err
				}
				user.SeenDedup[c.Job.DedupHash] = true
				if !hasPrior {
					created++
				}
				for _, p := range profiles {
					if err := s.repo.SkippedJobRepository.DeleteForJob(ctx, userId, c.Job.ID, p.ID, tx); err != nil {
						return err
					}
				}
			case hasPrior && !wantsAnalysis:
				if err := s.repo.UserJobMatchRepository.Delete(ctx, prior.ID, tx); err != nil {
					return err
				}
				removed++
			}
		}

		if err := s.repo.SkippedJobRepository.UpsertMany(ctx, skips, tx); err != nil {
			return err
		}

		logger.GetLogger().InfoCtx(ctx, "matched %d jobs for user %s: %d new matches, %d removed, %d skip records",
			len(candidates), userId, created, removed, len(skips))

		return nil
	})
}

// bestOutcome evaluates all of the user's profiles and keeps the highest-scoring pass.
func (s *matchingService) bestOutcome(
	c *Candidate, profiles []entity.SearchProfile, user *UserData, now time.Time, userId string,
) (*Outcome, entity.SearchProfile, []entity.SkippedJob, bool) {
	var best *Outcome
	var bestProfile entity.SearchProfile
	var skips []entity.SkippedJob
	wantsAnalysis := false

	for _, p := range profiles {
		out := s.evaluator.Evaluate(c, p, user, now)

		switch {
		case out.Passed:
			if best == nil || out.Score.Total > best.Score.Total {
				o := out
				best, bestProfile = &o, p
			}
		case out.NeedsAnalysis:
			wantsAnalysis = true
		default:
			skips = append(skips, entity.SkippedJob{
				BaseModel: entity.BaseModel{ID: entity.NewID()},
				UserId:    userId, JobId: c.Job.ID, SearchProfileId: p.ID, Stage: string(out.Stage), Reason: out.Reason,
			})
		}
	}

	// keyword analyses are re-done by the LLM once a key is configured
	if c.Analysis != nil && c.Analysis.Provider == llm.ProviderKeyword && s.analyzer.HasLLM() && (best != nil || wantsAnalysis) {
		wantsAnalysis = true
	}

	return best, bestProfile, skips, wantsAnalysis
}

func (s *matchingService) saveMatch(
	ctx context.Context, tx *gorm.DB, c *Candidate, out Outcome, p entity.SearchProfile,
	userId string, prior entity.UserJobMatch, hasPrior bool,
) httperror.AppError {
	match := entity.UserJobMatch{UserId: userId, JobId: c.Job.ID}
	if hasPrior {
		match = prior
	}

	match.CompanyId = c.Company.ID
	match.SearchProfileId = p.ID
	match.ResumeId = out.Resume.Resume.ID
	match.ResumeVersionId = out.Resume.VersionId
	match.Score = out.Score.Total
	match.MissingSkills = out.Score.Missing
	match.Reason = out.Score.Reason(out.Resume.Resume.Name)
	match.Tier = out.Tier
	match.DedupHash = c.Job.DedupHash
	match.JobPostedAt = c.Job.PostedAt
	match.CtcEstimateLpa = out.Ctc.EstimateLpa
	match.CtcSource = out.Ctc.Source
	match.ScoreBreakdown = entity.StringMap{
		"role": fmt.Sprintf(breakdownFormat, out.Score.Role), "mustHave": fmt.Sprintf(breakdownFormat, out.Score.MustHave),
		"niceToHave": fmt.Sprintf(breakdownFormat, out.Score.NiceToHave), "similarity": fmt.Sprintf(breakdownFormat, out.Score.Similarity),
		"similarityUsed": fmt.Sprint(out.Score.SimilarityUsed), "ctcLevel": out.Ctc.Level,
	}

	status := statusFor(p, out)
	// an approved (QUEUED) match stays approved when it is re-scored
	if !hasPrior || prior.Status != matchstatusenum.QUEUED || status == matchstatusenum.QUEUED {
		match.Status = status
	}

	_, err := s.repo.UserJobMatchRepository.Save(ctx, match, tx)

	return err
}

// statusFor applies the apply mode: review first, full auto, or auto above a score.
func statusFor(p entity.SearchProfile, out Outcome) matchstatusenum.MatchStatus {
	if out.Ctc.ForceReview {
		return matchstatusenum.REVIEW
	}

	switch p.ApplyMode {
	case applymodeenum.FULL_AUTO:
		return matchstatusenum.QUEUED
	case applymodeenum.AUTO_ABOVE_SCORE:
		if out.Score.Total >= float64(p.AutoApplyMinScore) {
			return matchstatusenum.QUEUED
		}
		return matchstatusenum.REVIEW
	default:
		return matchstatusenum.REVIEW
	}
}

// loadUser gathers the user's resumes, dedup keys, recent applications and bands once per batch.
func (s *matchingService) loadUser(
	ctx context.Context, userId string, candidates []*Candidate, jobIds []string,
) (*UserData, httperror.AppError) {
	resumes, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	versionIds := []string{}
	for _, r := range resumes {
		if r.CurrentVersionId != nil {
			versionIds = append(versionIds, *r.CurrentVersionId)
		}
	}

	versions, err := s.repo.ResumeVersionRepository.GetByIds(ctx, versionIds, nil)
	if err != nil {
		return nil, err
	}

	embeddings := map[string][]float32{}
	for _, v := range versions {
		if v.Embedding != nil {
			embeddings[v.ID] = v.Embedding.Slice()
		}
	}

	user := &UserData{UserId: userId, PerCompanyLimit: s.settings.DefaultCompanyCap}
	for _, r := range resumes {
		if r.CurrentVersionId != nil {
			user.Resumes = append(user.Resumes, UsableResume{Resume: r, VersionId: *r.CurrentVersionId, Embedding: embeddings[*r.CurrentVersionId]})
		}
	}

	if user.SeenDedup, err = s.repo.UserJobMatchRepository.GetDedupHashes(ctx, userId, jobIds, nil); err != nil {
		return nil, err
	}

	since := s.now().Add(-s.settings.CompanyCooldown)
	if user.CompanyApplied, err = s.repo.UserJobMatchRepository.CountAppliedByCompany(ctx, userId, since, nil); err != nil {
		return nil, err
	}

	controls, err := s.repo.UserControlsRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}
	if controls != nil {
		user.PerCompanyLimit = controls.PerCompanyMonthlyLimit
	}

	companyIds := []string{}
	for _, c := range candidates {
		companyIds = append(companyIds, c.Company.ID)
	}

	bands, err := s.repo.SalaryBandRepository.GetForCompanies(ctx, companyIds, userId, nil)
	if err != nil {
		return nil, err
	}

	user.Bands = indexBands(bands)

	return user, nil
}

// indexBands keys bands by company and level; the user's own band replaces the shared one.
func indexBands(bands []entity.SalaryBand) map[string]map[string]entity.SalaryBand {
	result := map[string]map[string]entity.SalaryBand{}

	for _, b := range bands {
		if result[b.CompanyId] == nil {
			result[b.CompanyId] = map[string]entity.SalaryBand{}
		}
		if _, exists := result[b.CompanyId][b.Level]; exists && b.UserId == nil {
			continue
		}
		result[b.CompanyId][b.Level] = b
	}

	return result
}

func (s *matchingService) queueAnalyses(
	ctx context.Context, candidates []*Candidate, need map[string]bool, priority int,
) httperror.AppError {
	for _, c := range candidates {
		if !need[c.Job.ID] {
			continue
		}

		if err := s.jobQueue.Enqueue(ctx, queue.AnalyzeJobArgs{JobId: c.Job.ID}, &river.InsertOpts{
			Queue:       queue.QueueLLM,
			Priority:    priority,
			MaxAttempts: s.settings.AnalyzeMaxAttempts,
			UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: waitingStates()},
		}, nil); err != nil {
			return err
		}
	}

	return nil
}

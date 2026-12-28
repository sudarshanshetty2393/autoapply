package matching

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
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

	// decide first, outside the transaction: a close call between resumes may ask the AI, which must not hold
	// the database open
	decisions, skips := s.decide(ctx, userId, profiles, candidates, existing, user, now, needAnalysis)

	// tailored files the re-match leaves without use: deleted only once the transaction has committed
	unused := []string{}
	err = s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		unused = unused[:0]
		// the AI may have taken a while: a match the user picked, approved or rejected meanwhile stays as they left it
		if err := s.repo.UserRepository.LockById(ctx, userId, tx); err != nil {
			return err
		}
		current, err := s.repo.UserJobMatchRepository.GetByUserJobs(ctx, userId, jobIds, tx)
		if err != nil {
			return err
		}
		for _, d := range decisions {
			if d.overtaken(current) {
				continue
			}
			c, prior, hasPrior, best, bestProfile, wantsAnalysis := d.c, d.prior, d.hasPrior, d.best, d.bestProfile, d.wantsAnalysis

			switch {
			case best != nil:
				if err := s.saveMatch(ctx, tx, c, *best, bestProfile, userId, prior, hasPrior, &unused); err != nil {
					return err
				}
				if d.wantsReview {
					if err := s.queueReview(ctx, tx, userId, c.Job.ID, best.Resume.VersionId); err != nil {
						return err
					}
				}
				user.SeenDedup[c.Job.DedupHash] = true
				if !hasPrior {
					created++
				}
				if err := s.clearSkips(ctx, tx, userId, c.Job.ID, profiles); err != nil {
					return err
				}
			case hasPrior && !wantsAnalysis:
				if err := s.repo.UserJobMatchRepository.Delete(ctx, prior.ID, tx); err != nil {
					return err
				}
				if prior.TailoredKey != nil {
					unused = append(unused, *prior.TailoredKey)
				}
				removed++
			}
		}

		if err := s.saveSkips(ctx, tx, skips, now); err != nil {
			return err
		}

		logger.GetLogger().InfoCtx(ctx, "matched %d jobs for user %s: %d new matches, %d removed, %d skip records",
			len(candidates), userId, created, removed, len(skips))

		return nil
	})
	if err == nil {
		s.deleteFiles(ctx, unused)
	}

	return err
}

// matchDecision is what matching decided for one job: its best outcome (nil: skipped) and what it waits for.
type matchDecision struct {
	c             *Candidate
	prior         entity.UserJobMatch
	hasPrior      bool
	best          *Outcome
	bestProfile   entity.SearchProfile
	wantsAnalysis bool
	wantsReview   bool
}

// overtaken: the match changed since it was read (picked, approved, rejected…), so the decision no longer holds.
func (d matchDecision) overtaken(current map[string]entity.UserJobMatch) bool {
	now, has := current[d.c.Job.ID]

	return has != d.hasPrior || has && (now.Picked != d.prior.Picked || now.Status != d.prior.Status)
}

func (s *matchingService) clearSkips(
	ctx context.Context, tx *gorm.DB, userId string, jobId string, profiles []entity.SearchProfile,
) httperror.AppError {
	for _, p := range profiles {
		if err := s.repo.SkippedJobRepository.DeleteForJob(ctx, userId, jobId, p.ID, tx); err != nil {
			return err
		}
	}

	return nil
}

// decide runs every job through the user's profiles, settles close calls between resumes and blends in fit reviews.
// Jobs whose match the user has acted on (Locked statuses) are left alone.
func (s *matchingService) decide(
	ctx context.Context, userId string, profiles []entity.SearchProfile, candidates []*Candidate,
	existing map[string]entity.UserJobMatch, user *UserData, now time.Time, needAnalysis map[string]bool,
) ([]matchDecision, []entity.SkippedJob) {
	var (
		decisions []matchDecision
		skips     []entity.SkippedJob
	)
	for _, c := range candidates {
		prior, hasPrior := existing[c.Job.ID]
		// a job the user picked is theirs to decide on, whatever their search says
		if hasPrior && (prior.Picked || slices.Contains(matchstatusenum.Locked, prior.Status)) {
			continue
		}

		best, bestProfile, jobSkips, wantsAnalysis := s.bestOutcome(c, profiles, user, now, userId)
		skips = append(skips, jobSkips...)
		if wantsAnalysis {
			needAnalysis[c.Job.ID] = true
		}

		wantsReview := false
		if best != nil {
			s.settleResume(ctx, c, best, prior, hasPrior, float64(bestProfile.MinMatchScore))
			wantsReview = s.applyFit(c, best, bestProfile, user)
		}

		decisions = append(decisions, matchDecision{
			c: c, prior: prior, hasPrior: hasPrior, best: best, bestProfile: bestProfile, wantsAnalysis: wantsAnalysis,
			wantsReview: wantsReview,
		})
	}

	return decisions, skips
}

// saveSkips records why jobs were skipped: title skips as counts (and a few examples), the rest as rows.
func (s *matchingService) saveSkips(ctx context.Context, tx *gorm.DB, skips []entity.SkippedJob, now time.Time) httperror.AppError {
	rows, counts := splitTitleSkips(skips, s.settings.TitleSkipSamples, now)
	if err := s.repo.SkippedJobRepository.UpsertMany(ctx, rows, tx); err != nil {
		return err
	}
	if err := s.repo.SkippedJobRepository.AddCounts(ctx, counts, tx); err != nil {
		return err
	}

	// each run adds up to TitleSkipSamples examples, and a crawl of every company is its own run: keep only the
	// newest examples per user now, not at the nightly cleanup
	trimmed := map[string]bool{}
	for _, c := range counts {
		if trimmed[c.UserId] {
			continue
		}
		trimmed[c.UserId] = true
		if err := s.repo.SkippedJobRepository.TrimStage(ctx, c.UserId, string(skipstageenum.TITLE), s.settings.TitleSkipSamples, tx); err != nil {
			return err
		}
	}

	return nil
}

// splitTitleSkips: most jobs are skipped for their title, and a row for each (per user, per job) is what made the
// skip log grow with users times jobs. Title skips become counts per reason and day; only the first samples of
// them are kept as rows, to show as examples (the daily cleanup keeps the newest of those).
func splitTitleSkips(skips []entity.SkippedJob, samples int, now time.Time) ([]entity.SkippedJob, []repository.SkipCount) {
	kept := skips[:0:0]
	byKey := map[[3]string]int{}
	order := [][3]string{}
	sampled := 0

	for _, sk := range skips {
		if sk.Stage != string(skipstageenum.TITLE) {
			kept = append(kept, sk)
			continue
		}
		key := [3]string{sk.UserId, sk.SearchProfileId, sk.Reason}
		if _, ok := byKey[key]; !ok {
			order = append(order, key)
		}
		byKey[key]++
		if sampled < samples {
			kept = append(kept, sk)
			sampled++
		}
	}

	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	counts := make([]repository.SkipCount, 0, len(order))
	for _, key := range order {
		counts = append(counts, repository.SkipCount{UserId: key[0], SearchProfileId: key[1], Day: day, Reason: key[2], Jobs: byKey[key]})
	}

	return kept, counts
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

	// keyword analyses are re-done by the LLM once a key is configured, for jobs that aren't a loose fit
	if c.Analysis != nil && c.Analysis.Provider == llm.ProviderKeyword && s.analyzer.HasLLM() &&
		(wantsAnalysis || best != nil && best.Score.Total >= float64(bestProfile.MinMatchScore)) {
		wantsAnalysis = true
	}

	return best, bestProfile, skips, wantsAnalysis
}

func (s *matchingService) saveMatch(
	ctx context.Context, tx *gorm.DB, c *Candidate, out Outcome, p entity.SearchProfile,
	userId string, prior entity.UserJobMatch, hasPrior bool, unused *[]string,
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
	match.Reason = out.Score.Reason()
	match.ResumePick = out.ResumePick
	if match.ResumePick == "" {
		match.ResumePick = resumepickenum.SCORE
	}
	match.ResumeReason = &out.ResumeReason
	match.Tier = out.Tier
	match.DedupHash = c.Job.DedupHash
	match.JobPostedAt = c.Job.PostedAt
	match.CtcEstimateLpa = out.Ctc.EstimateLpa
	match.CtcSource = out.Ctc.Source
	match.ScoreBreakdown = entity.StringMap{
		"role": fmt.Sprintf(breakdownFormat, out.Score.Role), "mustHave": fmt.Sprintf(breakdownFormat, out.Score.MustHave),
		"niceToHave": fmt.Sprintf(breakdownFormat, out.Score.NiceToHave), "similarity": fmt.Sprintf(breakdownFormat, out.Score.Similarity),
		"similarityUsed": fmt.Sprint(out.Score.SimilarityUsed), "ctcLevel": out.Ctc.Level,
		"quick": fmt.Sprintf(breakdownFormat, out.QuickScore),
	}
	if out.Score.ExperienceUsed {
		match.ScoreBreakdown["experience"] = fmt.Sprintf(breakdownFormat, out.Score.Experience)
	}
	if out.Fit != nil {
		match.ScoreBreakdown["fit"] = fmt.Sprint(out.Fit.Score)
		match.ScoreBreakdown["fitVerdict"] = out.Fit.Verdict
	}

	status := s.statusFor(p, out)
	// a match the user approved stays approved when it is re-scored; one queued automatically goes back to them when
	// their search no longer allows that
	if !hasPrior || prior.Status != matchstatusenum.QUEUED || !prior.ApprovedByUser {
		match.Status, match.ApprovedByUser = status, false
	}

	if _, err := s.repo.UserJobMatchRepository.Save(ctx, match, tx); err != nil {
		return err
	}
	if hasPrior && !keepsTailored(prior, match) {
		if err := s.repo.UserJobMatchRepository.ClearTailored(ctx, userId, prior.ID, tx); err != nil {
			return err
		}
		if prior.TailoredKey != nil {
			*unused = append(*unused, *prior.TailoredKey)
		}
	}

	return nil
}

// keepsTailored: a re-score keeps a match's tailored resume only while it still stands for the user's choice: a
// proposal on a match still in review, or one approved with it on a match still queued from that approval with the
// same resume. A match brought back after a stop, a reject or an expiry, or switched to another resume, loses it.
func keepsTailored(prior entity.UserJobMatch, now entity.UserJobMatch) bool {
	if prior.TailoredState == nil {
		return true
	}
	if *prior.TailoredState == tailorstateenum.PROPOSED {
		return now.Status == matchstatusenum.REVIEW
	}

	return prior.Status == matchstatusenum.QUEUED && now.Status == matchstatusenum.QUEUED &&
		prior.ResumeVersionId == now.ResumeVersionId
}

// deleteFiles removes stored files nothing points to any more; a failure only leaves a file behind.
func (s *matchingService) deleteFiles(ctx context.Context, keys []string) {
	if s.files == nil {
		return
	}
	for _, key := range keys {
		if err := s.files.Delete(ctx, key); err != nil {
			logger.GetLogger().WarnCtx(ctx, "could not delete stored file %s: %s", key, err.Message)
		}
	}
}

// statusFor applies the apply mode. Every job that passes the filters is a match, so automatic applying has its own
// floor: weaker matches wait for the user, whatever the mode.
// While the bot is off (APPLY_BOTENABLED) nothing applies by itself, so every match waits for the user.
func (s *matchingService) statusFor(p entity.SearchProfile, out Outcome) matchstatusenum.MatchStatus {
	if s.settings.BotEnabled && !out.Ctc.ForceReview && queuesItself(p, out.Score.Total) {
		return matchstatusenum.QUEUED
	}

	return matchstatusenum.REVIEW
}

// queuesItself: the search applies to a match with this score without asking.
func queuesItself(p entity.SearchProfile, score float64) bool {
	switch p.ApplyMode {
	case applymodeenum.FULL_AUTO:
		return score >= float64(p.MinMatchScore)
	case applymodeenum.AUTO_ABOVE_SCORE:
		return score >= float64(p.AutoApplyMinScore)
	default:
		return false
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

	versionById := map[string]entity.ResumeVersion{}
	for _, v := range versions {
		versionById[v.ID] = v
	}

	user := &UserData{UserId: userId, PerCompanyLimit: s.settings.DefaultCompanyCap}
	for _, r := range resumes {
		if r.CurrentVersionId == nil {
			continue
		}
		user.Resumes = append(user.Resumes, usableResume(r, versionById[*r.CurrentVersionId]))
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

	if user.Reviews, err = s.repo.FitReviewRepository.ForJobs(ctx, userId, jobIds, nil); err != nil {
		return nil, err
	}
	if s.settings.FitReviewsPerMonth > 0 && s.analyzer.HasLLM() {
		used, err := s.repo.FitReviewRepository.CountSince(ctx, userId, monthStart(s.now()), nil)
		if err != nil {
			return nil, err
		}
		user.ReviewsLeft = max(0, s.settings.FitReviewsPerMonth-int(used))
	}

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

// usableResume is a resume as matching uses it: confirmed skills (or the ones read from it until the user
// confirms), its embedding and the AI's reading of it.
func usableResume(r entity.Resume, v entity.ResumeVersion) UsableResume {
	u := UsableResume{Resume: r, VersionId: v.ID, Skills: r.Skills, FocusStack: v.FocusStack}
	if u.VersionId == "" && r.CurrentVersionId != nil {
		u.VersionId = *r.CurrentVersionId
	}
	if r.SkillsConfirmedAt == nil || len(r.Skills) == 0 {
		u.Skills = v.SuggestedSkills
	}
	if v.Embedding != nil {
		u.Embedding = v.Embedding.Slice()
	}
	if v.FocusRole != nil {
		u.FocusRole = *v.FocusRole
	}
	if v.FocusSummary != nil {
		u.FocusSummary = *v.FocusSummary
	}
	u.ExperienceYears = v.FocusExperienceYears

	return u
}

// settleResume decides a close call between resumes. The user's own choice stays while that resume is usable;
// an earlier AI pick is kept while it is still a close-call option; otherwise the AI picks from the resumes'
// focus and says why. Without the AI (or when it fails), and for loose fits (under floor), the score's pick stands.
func (s *matchingService) settleResume(
	ctx context.Context, c *Candidate, out *Outcome, prior entity.UserJobMatch, hasPrior bool, floor float64,
) {
	if hasPrior && prior.ResumePick == resumepickenum.USER {
		if ch, ok := findChoice(out.Choices, prior.ResumeId); ok {
			out.useChoice(ch, resumepickenum.USER, valueOr(prior.ResumeReason, ch.Resume.Resume.Name+": chosen by you"))
			return
		}
	}

	if len(out.Close) < 2 { //nolint:mnd // a close call needs two resumes
		return
	}

	if hasPrior && prior.ResumePick == resumepickenum.AI && prior.ResumeReason != nil {
		if ch, ok := findChoice(out.Close, prior.ResumeId); ok {
			out.useChoice(ch, resumepickenum.AI, *prior.ResumeReason)
			return
		}
	}

	if !s.analyzer.HasLLM() || out.Score.Total < floor {
		return
	}

	options := make([]llm.ResumeOption, 0, len(out.Close))
	for _, ch := range out.Close {
		options = append(options, llm.ResumeOption{
			Name: ch.Resume.Resume.Name, Role: ch.Resume.FocusRole, MainStack: ch.Resume.FocusStack, Summary: ch.Resume.FocusSummary,
		})
	}

	idx, reason, err := s.analyzer.PickResume(ctx, jobBrief(c), options)
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "resume pick for job %s fell back to the score: %v", c.Job.ID, err)
		return
	}

	ch := out.Close[idx]
	out.useChoice(ch, resumepickenum.AI, ch.Resume.Resume.Name+": "+reason)
}

// jobBrief is what the AI sees of a job when picking a resume: its title and the analysis, not the full text.
func jobBrief(c *Candidate) string {
	a := c.Analysis
	return fmt.Sprintf("Job title: %s\nCompany: %s\nKind of work: %s, seniority %s\nMain requirements: %s\nNice to have: %s\nDomain: %s",
		c.Job.Title, c.Company.Name, a.RoleCategory, a.Seniority,
		strings.Join(a.MustHaveSkills, ", "), strings.Join(a.NiceToHaveSkills, ", "), a.Domain)
}

func findChoice(choices []ResumeChoice, resumeId string) (ResumeChoice, bool) {
	for _, ch := range choices {
		if ch.Resume.Resume.ID == resumeId {
			return ch, true
		}
	}

	return ResumeChoice{}, false
}

func valueOr(v *string, fallback string) string {
	if v == nil || *v == "" {
		return fallback
	}

	return *v
}

// refreshPicked moves the jobs the user picked, which re-matching leaves alone, to the resume in use: the same
// resume's current version, or the default one when that resume is gone. One approved with a tailored file keeps it.
func (s *matchingService) refreshPicked(ctx context.Context, userId string) httperror.AppError {
	resumes, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
	if err != nil {
		return err
	}
	resumes = slices.DeleteFunc(resumes, func(r entity.Resume) bool { return r.CurrentVersionId == nil })
	if len(resumes) == 0 {
		return nil
	}

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if err := s.repo.UserRepository.LockById(ctx, userId, tx); err != nil {
			return err
		}
		picked, err := s.repo.UserJobMatchRepository.PickedWaiting(ctx, userId, tx)
		if err != nil {
			return err
		}
		for _, m := range picked {
			use := resumes[0]
			if i := slices.IndexFunc(resumes, func(r entity.Resume) bool { return r.ID == m.ResumeId }); i >= 0 {
				use = resumes[i]
			}
			if m.ResumeVersionId == *use.CurrentVersionId {
				continue
			}
			if m.ResumeId != use.ID {
				reason := use.Name + ": the resume you had picked is gone"
				m.ResumePick, m.ResumeReason = resumepickenum.SCORE, &reason
			}
			m.ResumeId, m.ResumeVersionId = use.ID, *use.CurrentVersionId
			if _, err := s.repo.UserJobMatchRepository.Save(ctx, m, tx); err != nil {
				return err
			}
		}

		return nil
	})
}

package matching

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// applyFit blends the job's fit review (for the picked resume) into the match's score, which only orders matches and
// guards automatic applying. With no review yet it reports whether to ask for one: only for jobs whose quick score
// reaches the search's minimum.
func (s *matchingService) applyFit(c *Candidate, out *Outcome, p entity.SearchProfile, u *UserData) bool {
	out.QuickScore = out.Score.Total

	review, ok := u.Reviews[repository.FitKey(c.Job.ID, out.Resume.VersionId)]
	if !ok {
		return s.analyzer.HasLLM() && out.QuickScore >= float64(p.MinMatchScore)
	}

	out.Fit = &review
	out.Score.Total = blendFit(out.QuickScore, review.Score, s.settings.FitWeight)

	return false
}

// blendFit: the review's share of the score is weight, the quick score has the rest.
func blendFit(quick float64, fit int, weight float64) float64 {
	weight = math.Min(1, math.Max(0, weight))

	return math.Round((quick*(1-weight)+float64(fit)*weight)*tenths) / tenths
}

// queueBest has the best of a user's new matches reviewed once the current ones are in.
func (s *matchingService) queueBest(ctx context.Context, tx *gorm.DB, userId string, decisions []matchDecision) httperror.AppError {
	if !slices.ContainsFunc(decisions, func(d matchDecision) bool { return d.best != nil && d.wantsReview }) {
		return nil
	}
	window, runAt := s.window(s.settings.ReviewDelay)

	return s.jobQueue.Enqueue(ctx, queue.ReviewBestArgs{UserId: userId, Window: window}, &river.InsertOpts{
		Queue:       queue.QueueUser,
		MaxAttempts: s.settings.MatchMaxAttempts,
		ScheduledAt: runAt,
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: waitingStates()},
	}, tx)
}

// maxReviewsAtOnce are queued for a plan without a review limit.
const maxReviewsAtOnce = 200

// ReviewBest queues AI reviews for the user's matches that have none, best first, as far as their plan goes. The first
// few go ahead of everyone's other reviews, so nobody new waits behind someone with hundreds of matches. When the plan
// limits the matches a user can open, only those few are reviewed unasked: the rest is kept for the ones they open.
func (s *matchingService) ReviewBest(ctx context.Context, userId string) httperror.AppError {
	if !s.analyzer.HasLLM() {
		return nil
	}
	access, err := s.plans.Access(ctx, userId)
	if err != nil {
		return err
	}
	left, err := s.plans.Left(ctx, userId, featureenum.AI_REVIEWS, "")
	if err != nil {
		return err
	}
	first, n := s.settings.FirstReviews, left.Credits
	if access.All(featureenum.AI_REVIEWS) {
		n = maxReviewsAtOnce
	} else {
		first = max(0, first-(access.Limit(featureenum.AI_REVIEWS)-left.Credits))
	}
	if !access.All(featureenum.MATCH_VIEWS) {
		n = min(n, first)
	}
	if n <= 0 {
		return nil
	}

	best, err := s.repo.UserJobMatchRepository.Unreviewed(ctx, userId, n, nil)
	if err != nil {
		return err
	}
	for i, m := range best {
		priority := queue.PriorityBackground
		if i < first {
			priority = queue.PriorityUser
		}
		if err := s.queueReview(ctx, nil, userId, m.JobId, m.ResumeVersionId, priority); err != nil {
			return err
		}
	}

	return nil
}

func (s *matchingService) queueReview(
	ctx context.Context, tx *gorm.DB, userId, jobId, versionId string, priority int,
) httperror.AppError {
	return s.jobQueue.Enqueue(ctx, queue.FitReviewArgs{UserId: userId, JobId: jobId, ResumeVersionId: versionId}, &river.InsertOpts{
		Queue:       queue.QueueLLM,
		Priority:    priority,
		MaxAttempts: max(s.settings.FitMaxAttempts, 1),
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: waitingStates()},
	}, tx)
}

var errReviewRunning = errors.New("this job is already being reviewed")

// ReviewFit has the AI read the user's resume version (contact details and name removed) against the job, saves
// the review and re-matches the job for the user so the review counts. Nothing happens when the job closed, the
// resume can't be read, a review exists, or the plan's reviews are used up.
func (s *matchingService) ReviewFit(ctx context.Context, args queue.FitReviewArgs) error {
	if !s.analyzer.HasLLM() {
		return nil
	}

	// two clicks on one job ask once
	key := args.UserId + "/" + repository.FitKey(args.JobId, args.ResumeVersionId)
	if _, busy := s.reviewing.LoadOrStore(key, true); busy {
		return errReviewRunning
	}
	defer s.reviewing.Delete(key)

	existing, appErr := s.repo.FitReviewRepository.Get(ctx, args.UserId, args.JobId, args.ResumeVersionId, nil)
	if appErr != nil || existing != nil {
		return asErr(appErr)
	}

	job, appErr := s.repo.JobRepository.GetById(ctx, args.JobId, nil)
	if appErr != nil || job == nil || job.Status != jobstatusenum.OPEN {
		return asErr(appErr)
	}
	version, appErr := s.repo.ResumeVersionRepository.GetById(ctx, args.ResumeVersionId, nil)
	if appErr != nil || version == nil || version.ExtractedText == nil || version.UserId != args.UserId {
		return asErr(appErr)
	}

	review, err := s.askReview(ctx, args, *job, *version.ExtractedText)
	if err != nil || review == nil {
		return err
	}
	logger.GetLogger().InfoCtx(ctx, "fit review for user %s, job %s: %s %d by %s",
		args.UserId, args.JobId, review.Verdict, review.Score, review.Provider)

	// the review is saved and counted: a failed re-match only delays it showing in the match's score
	if err := s.MatchJobs(ctx, []string{args.JobId}, args.UserId); err != nil {
		logger.GetLogger().WarnCtx(ctx, "re-matching job %s after its review failed: %s", args.JobId, err.Message)
	}

	return nil
}

// asErr turns an AppError (nil-able pointer) into an error without a typed-nil.
func asErr(err httperror.AppError) error {
	if err == nil {
		return nil
	}

	return (*httperror.HTTPError)(err)
}

// askReview takes one of the plan's reviews, asks the AI and saves its answer; nil when none are left.
func (s *matchingService) askReview(
	ctx context.Context, args queue.FitReviewArgs, job entity.Job, resumeText string,
) (*llm.FitReview, error) {
	company := ""
	if c, err := s.repo.CompanyRepository.GetById(ctx, job.CompanyId, nil); err == nil && c != nil {
		company = c.Name
	}
	names := []string{}
	if user, err := s.repo.UserRepository.GetById(ctx, args.UserId, nil); err == nil && user != nil && user.Name != nil {
		names = append(names, *user.Name)
	}

	// taken before the AI is asked, so requests at the same time can't go over the limit
	item := repository.FitKey(args.JobId, args.ResumeVersionId)
	if appErr := s.plans.Take(ctx, args.UserId, featureenum.AI_REVIEWS, item, nil); appErr != nil {
		if appErr.Code == httperror.PAYMENT_REQUIRED {
			logger.GetLogger().InfoCtx(ctx, "user %s has no fit reviews left", args.UserId)
			return nil, nil
		}
		return nil, asErr(appErr)
	}
	giveBack := func() { s.plans.GiveBack(ctx, args.UserId, featureenum.AI_REVIEWS, item) }

	review, err := s.analyzer.ReviewFit(ctx, job.Title, company, job.JdText, llm.RedactContacts(resumeText, names...))
	if err != nil {
		giveBack()
		return nil, err
	}

	if appErr := s.repo.FitReviewRepository.Save(ctx, entity.FitReview{
		UserId: args.UserId, JobId: args.JobId, ResumeVersionId: args.ResumeVersionId, Score: review.Score,
		Verdict: review.Verdict, Reasons: review.Reasons, Gaps: review.Gaps, Provider: review.Provider,
	}, nil); appErr != nil {
		giveBack()
		return nil, asErr(appErr)
	}

	return &review, nil
}

package matching

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// applyFit blends the job's fit review (for the picked resume) into the match's score. A match the review puts
// below the search's minimum score becomes a skip that says why. With no review yet it asks for one while the
// user's monthly reviews last.
func (s *matchingService) applyFit(
	c *Candidate, out *Outcome, p entity.SearchProfile, u *UserData, userId string,
) (*entity.SkippedJob, bool) {
	out.QuickScore = out.Score.Total

	review, ok := u.Reviews[repository.FitKey(c.Job.ID, out.Resume.VersionId)]
	if !ok {
		if u.ReviewsLeft <= 0 {
			return nil, false
		}
		u.ReviewsLeft--

		return nil, true
	}

	out.Fit = &review
	out.Score.Total = blendFit(out.QuickScore, review.Score, s.settings.FitWeight)
	if out.Score.Total >= float64(p.MinMatchScore) {
		return nil, false
	}

	return &entity.SkippedJob{
		UserId: userId, JobId: c.Job.ID, SearchProfileId: p.ID, Stage: string(skipstageenum.SCORE),
		Reason: fitSkipReason(review, out.Score.Total, p.MinMatchScore),
	}, false
}

// blendFit: the review's share of the score is weight, the quick score has the rest.
func blendFit(quick float64, fit int, weight float64) float64 {
	weight = math.Min(1, math.Max(0, weight))

	return math.Round((quick*(1-weight)+float64(fit)*weight)*tenths) / tenths
}

func fitSkipReason(r entity.FitReview, total float64, minScore int) string {
	reason := fmt.Sprintf("AI review: %s fit, score %.1f is below your minimum %d", strings.ToLower(r.Verdict), total, minScore)
	if len(r.Gaps) > 0 {
		reason += " (" + r.Gaps[0] + ")"
	}

	return reason
}

func (s *matchingService) queueReview(ctx context.Context, tx *gorm.DB, userId, jobId, versionId string) httperror.AppError {
	return s.jobQueue.Enqueue(ctx, queue.FitReviewArgs{UserId: userId, JobId: jobId, ResumeVersionId: versionId}, &river.InsertOpts{
		Queue:       queue.QueueLLM,
		Priority:    queue.PriorityBackground,
		MaxAttempts: max(s.settings.FitMaxAttempts, 1),
		UniqueOpts:  river.UniqueOpts{ByArgs: true, ByState: waitingStates()},
	}, tx)
}

var errReviewRunning = errors.New("this job is already being reviewed")

// FeatureFitReview is the metered name of one fit review, counted per calendar month.
const FeatureFitReview = "fit_review"

// ReviewFit has the AI read the user's resume version (contact details and name removed) against the job, saves
// the review and re-matches the job for the user so the review counts. Nothing happens when the job closed, the
// resume can't be read, a review exists, or the month's reviews are used up.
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

	used, appErr := s.repo.FitReviewRepository.CountSince(ctx, args.UserId, monthStart(s.now()), nil)
	if appErr != nil {
		return asErr(appErr)
	}
	if int(used) >= s.settings.FitReviewsPerMonth {
		logger.GetLogger().InfoCtx(ctx, "user %s has used this month's %d fit reviews", args.UserId, s.settings.FitReviewsPerMonth)
		return nil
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

// monthStart is the first moment of now's calendar month (in now's location): the review limit resets then.
func monthStart(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
}

// asErr turns an AppError (nil-able pointer) into an error without a typed-nil.
func asErr(err httperror.AppError) error {
	if err == nil {
		return nil
	}

	return (*httperror.HTTPError)(err)
}

// askReview takes one of the month's reviews, asks the AI and saves its answer; nil when none are left.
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

	// reserved before the AI is asked, so requests at the same time can't go over the month's limit
	month := monthStart(s.now())
	ok, appErr := s.repo.FeatureUsageRepository.Take(ctx, args.UserId, FeatureFitReview, month, s.settings.FitReviewsPerMonth, nil)
	if appErr != nil || !ok {
		return nil, asErr(appErr)
	}
	giveBack := func() {
		if err := s.repo.FeatureUsageRepository.GiveBack(context.WithoutCancel(ctx), args.UserId, FeatureFitReview, month, nil); err != nil {
			logger.GetLogger().WarnCtx(ctx, "returning a fit review to user %s failed: %s", args.UserId, err.Message)
		}
	}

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

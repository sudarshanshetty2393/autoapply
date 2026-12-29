// Package plan decides what each user may do: Free, Pro and Pro+ limits, the credits spent and what is locked. Every
// other service asks it before doing (or showing) something limited; the web app only draws what the server decided.
package plan

import (
	"context"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// Gate is what the other services ask. Its refusals are 402 with a sentence for the user.
type Gate interface {
	Access(ctx context.Context, userId string) (Access, httperror.AppError)
	// Need refuses when the plan doesn't have the feature
	Need(ctx context.Context, userId string, f featureenum.Feature) httperror.AppError
	// Room refuses when the user already has as many (have) as the plan holds
	Room(ctx context.Context, userId string, f featureenum.Feature, have int64) httperror.AppError
	// Take spends a credit on an item, or uses another try of the credit already spent on it
	Take(ctx context.Context, userId string, f featureenum.Feature, itemId string, tx *gorm.DB) httperror.AppError
	// GiveBack returns what Take took, when the work failed; also when the request is already gone
	GiveBack(ctx context.Context, userId string, f featureenum.Feature, itemId string)
	// Left is how many credits are left (NoLimit: any number) and how many tries the item's own credit still has
	Left(ctx context.Context, userId string, f featureenum.Feature, itemId string) (Left, httperror.AppError)
	// Opened says which jobs the user may see in full: JOB_VIEWS for Find jobs, MATCH_VIEWS for matches
	Opened(ctx context.Context, userId string, f featureenum.Feature, jobIds []string) (Opened, httperror.AppError)
	// Show is asked before doing anything with a job: it refuses one that isn't opened, and remembers one seen on a plan
	// that opens all, so it stays open when that plan ends
	Show(ctx context.Context, userId string, f featureenum.Feature, jobId string) httperror.AppError
}

type PlanService interface {
	Gate
	Buyer
	Get(ctx context.Context, userId string) (PlanResponse, httperror.AppError)
	Set(ctx context.Context, adminId string, userId string, req SetPlanRequest) (UserPlanResponse, httperror.AppError)
	List(ctx context.Context) ([]UserPlanResponse, httperror.AppError)
}

// Left is what remains of a feature.
type Left struct {
	Credits int
	Tries   int
}

// Opened are the jobs a user may see in full.
type Opened struct {
	All bool
	ids map[string]bool
}

func (o Opened) Has(jobId string) bool { return o.All || o.ids[jobId] }

type planService struct {
	repo     repository.PlanRepository
	jobQueue queue.JobQueue
	settings Settings
	now      func() time.Time
}

func NewPlanService(repo repository.PlanRepository, jobQueue queue.JobQueue, settings Settings) PlanService {
	return &planService{repo: repo, jobQueue: jobQueue, settings: settings, now: time.Now}
}

func refuse(text string) httperror.AppError {
	return httperror.NewHTTPError(httperror.PAYMENT_REQUIRED, text)
}

func (s *planService) Access(ctx context.Context, userId string) (Access, httperror.AppError) {
	st, err := s.repo.Standing(ctx, userId, nil)
	if err != nil {
		return Access{}, err
	}
	if st == nil {
		return Access{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgUserNotFound)
	}

	return s.settings.accessOf(*st, s.now()), nil
}

func (s *planService) Need(ctx context.Context, userId string, f featureenum.Feature) httperror.AppError {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return err
	}
	if !a.Has(f) {
		return refuse(a.lockedText(f))
	}

	return nil
}

func (s *planService) Room(ctx context.Context, userId string, f featureenum.Feature, have int64) httperror.AppError {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return err
	}
	switch limit := a.Limit(f); {
	case limit == 0:
		return refuse(a.lockedText(f))
	case limit != NoLimit && have >= int64(limit):
		return refuse(a.FullText(f))
	}

	return nil
}

func (s *planService) Take(
	ctx context.Context, userId string, f featureenum.Feature, itemId string, tx *gorm.DB,
) httperror.AppError {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return err
	}

	return s.take(ctx, a, userId, f, itemId, tx)
}

func (s *planService) take(
	ctx context.Context, a Access, userId string, f featureenum.Feature, itemId string, tx *gorm.DB,
) httperror.AppError {
	if !a.Has(f) { // also when a credit of a plan that ended has tries left
		return refuse(a.lockedText(f))
	}
	now := s.now()
	local := now.In(s.settings.Location)
	c := repository.Credit{
		UserId: userId, Feature: f, ItemId: itemId, Tries: s.settings.Tries[f], Limit: a.Limit(f), Since: a.Since,
		Now: now, ExtraSince: a.PaidSince,
	}
	if f == featureenum.JOB_VIEWS && !a.Everything {
		c.PerDay = s.settings.JobViewsPerDay
		c.DayStart = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.settings.Location)
	}
	result, err := s.repo.Take(ctx, c, tx)
	if err != nil {
		return err
	}
	switch result {
	case repository.CreditUsedUp:
		return refuse(a.UsedUpText(f))
	case repository.CreditDayFull:
		return httperror.NewHTTPError(httperror.TOO_MANY_REQUESTS, fmt.Sprintf(MsgDayFull, c.PerDay))
	case repository.CreditTaken:
	}

	return nil
}

func (s *planService) GiveBack(ctx context.Context, userId string, f featureenum.Feature, itemId string) {
	if err := s.repo.GiveBack(context.WithoutCancel(ctx), userId, f, itemId, nil); err != nil {
		logger.GetLogger().WarnCtx(ctx, "returning a %s credit to user %s failed: %s", f, userId, err.Message)
	}
}

func (s *planService) Left(ctx context.Context, userId string, f featureenum.Feature, itemId string) (Left, httperror.AppError) {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return Left{}, err
	}
	switch {
	case a.All(f):
		return Left{Credits: NoLimit}, nil
	case !a.Has(f):
		return Left{}, nil
	}
	used, err := s.repo.Used(ctx, userId, a.Since, nil)
	if err != nil {
		return Left{}, err
	}
	extra, err := s.extras(ctx, userId, a)
	if err != nil {
		return Left{}, err
	}
	left := Left{Credits: max(0, a.Limit(f)-used[f]) + extra[f]}
	if tries := s.settings.Tries[f]; itemId != "" && tries > 0 {
		done, err := s.repo.LastTries(ctx, userId, f, itemId, nil)
		if err != nil {
			return Left{}, err
		}
		if done > 0 {
			left.Tries = max(0, tries-done)
		}
	}

	return left, nil
}

// extras are the credits left from packs.
func (s *planService) extras(ctx context.Context, userId string, a Access) (map[featureenum.Feature]int, httperror.AppError) {
	if a.PaidSince == nil {
		return map[featureenum.Feature]int{}, nil
	}

	return s.repo.Extras(ctx, userId, *a.PaidSince, nil)
}

// openedBy: opening a match also opens its job in Find jobs, not the other way round.
func openedBy(f featureenum.Feature) []featureenum.Feature {
	if f == featureenum.JOB_VIEWS {
		return []featureenum.Feature{featureenum.JOB_VIEWS, featureenum.MATCH_VIEWS}
	}

	return []featureenum.Feature{f}
}

func (s *planService) Opened(
	ctx context.Context, userId string, f featureenum.Feature, jobIds []string,
) (Opened, httperror.AppError) {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return Opened{}, err
	}
	if a.All(f) {
		return Opened{All: true}, nil
	}
	ids, err := s.repo.SpentOn(ctx, userId, openedBy(f), jobIds, nil)

	return Opened{ids: ids}, err
}

func (s *planService) Show(ctx context.Context, userId string, f featureenum.Feature, jobId string) httperror.AppError {
	a, err := s.Access(ctx, userId)
	if err != nil || a.Everything {
		return err
	}
	seen, err := s.repo.SpentOn(ctx, userId, openedBy(f), []string{jobId}, nil)
	switch {
	case err != nil || seen[jobId]:
		return err
	case a.All(f):
		return s.take(ctx, a, userId, f, jobId, nil)
	case f == featureenum.MATCH_VIEWS:
		return refuse(MsgOpenMatch)
	default:
		return refuse(MsgOpenFirst)
	}
}

func (s *planService) Get(ctx context.Context, userId string) (PlanResponse, httperror.AppError) {
	a, err := s.Access(ctx, userId)
	if err != nil {
		return PlanResponse{}, err
	}
	used, err := s.repo.Used(ctx, userId, a.Since, nil)
	if err != nil {
		return PlanResponse{}, err
	}
	extra, err := s.extras(ctx, userId, a)
	if err != nil {
		return PlanResponse{}, err
	}

	resp := PlanResponse{
		Plan: a.Plan, Everything: a.Everything, EndsAt: a.EndsAt, RefillsAt: a.RefillsAt,
		TailorTries: s.settings.Tries[featureenum.TAILORING], MessageTries: s.settings.Tries[featureenum.MESSAGES],
	}
	add := func(list []featureenum.Feature, counted bool) {
		for _, f := range list {
			r := FeatureResponse{Feature: f, Limit: a.Limit(f), Limits: s.settings.Limits[f]}
			if counted {
				r.Used = used[f]
			}
			r.Left = r.Limit
			if r.Limit > 0 {
				r.Extra = extra[f]
				r.Left = max(0, r.Limit-r.Used) + r.Extra
			}
			r.NextPlan, r.NextLimit = a.Next(f)
			resp.Features = append(resp.Features, r)
		}
	}
	add(featureenum.Counted, true)
	add(featureenum.Held, false)
	add(featureenum.Switches, false)

	return resp, nil
}

// Set gives a user a plan, or ends it. Moving between paid plans keeps the period, so what was used still counts.
func (s *planService) Set(
	ctx context.Context, adminId string, userId string, req SetPlanRequest,
) (UserPlanResponse, httperror.AppError) {
	if req.Days > s.settings.MaxDays {
		return UserPlanResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, fmt.Sprintf(MsgTooManyDays, s.settings.MaxDays))
	}
	st, err := s.repo.Standing(ctx, userId, nil)
	if err != nil {
		return UserPlanResponse{}, err
	}
	if st == nil {
		return UserPlanResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgUserNotFound)
	}

	now := s.now()
	active := st.Plan != nil && now.Before(*st.EndsAt)
	p := entity.UserPlan{
		UserId: userId, Plan: planenum.Plan(req.Plan), StartsAt: now, EndsAt: now.AddDate(0, 0, req.Days), GivenBy: &adminId,
	}
	switch {
	case req.Plan == "" && !active:
		return s.userResponse(*st), nil
	case req.Plan == "":
		p.Plan, p.StartsAt, p.EndsAt = *st.Plan, *st.StartsAt, now
	case active && *st.Plan != planenum.FREE && p.Plan != planenum.FREE:
		p.StartsAt = *st.StartsAt
	}
	if err := s.repo.Save(ctx, p, nil); err != nil {
		return UserPlanResponse{}, err
	}
	logger.GetLogger().InfoCtx(ctx, "admin %s set the plan of user %s to %q for %d days", adminId, userId, req.Plan, req.Days)

	// more AI reviews may have become available
	if err := s.jobQueue.Enqueue(ctx, queue.ReviewBestArgs{UserId: userId, Window: now.Unix()},
		&river.InsertOpts{Queue: queue.QueueUser}, nil); err != nil {
		logger.GetLogger().WarnCtx(ctx, "could not queue reviews for user %s: %s", userId, err.Message)
	}
	st.Plan, st.StartsAt, st.EndsAt = &p.Plan, &p.StartsAt, &p.EndsAt

	return s.userResponse(*st), nil
}

func (s *planService) List(ctx context.Context) ([]UserPlanResponse, httperror.AppError) {
	all, err := s.repo.Standings(ctx, nil)
	if err != nil {
		return nil, err
	}
	out := make([]UserPlanResponse, 0, len(all))
	for _, st := range all {
		out = append(out, s.userResponse(st))
	}

	return out, nil
}

func (s *planService) userResponse(st repository.PlanStanding) UserPlanResponse {
	a := s.settings.accessOf(st, s.now())

	return UserPlanResponse{UserId: st.UserId, Plan: a.Plan, Everything: a.Everything, EndsAt: a.EndsAt}
}

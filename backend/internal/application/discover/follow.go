package discover

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// Alerts sends a message to the user's linked chat (notification).
type Alerts interface {
	FollowedJobs(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError
}

func (s *discoverService) Follow(ctx context.Context, userId string, companyId string, follow bool) httperror.AppError {
	if follow {
		ids, err := s.repo.CompanyFollowRepository.Ids(ctx, userId, nil)
		if err != nil {
			return err
		}
		if !slices.Contains(ids, companyId) {
			if err := s.plans.Room(ctx, userId, featureenum.FOLLOWS, int64(len(ids))); err != nil {
				return err
			}
		}
	}

	return s.repo.CompanyFollowRepository.Set(ctx, userId, companyId, follow, nil)
}

func (s *discoverService) Followed(ctx context.Context, userId string) (FollowedResponse, httperror.AppError) {
	ids, err := s.repo.CompanyFollowRepository.Ids(ctx, userId, nil)

	return FollowedResponse{CompanyIds: ids}, err
}

// settleTime: a crawl stamps its new jobs before it has saved them all, so the newest minutes wait for the next look.
const settleTime = 5 * time.Minute

// SendFollowAlerts looks for jobs that came in at followed companies since the last look and fit the user, and sends
// each user one message naming the best.
func (s *discoverService) SendFollowAlerts(ctx context.Context, alerts Alerts) httperror.AppError {
	users, err := s.repo.CompanyFollowRepository.ToAlert(ctx, nil)
	if err != nil {
		return err
	}
	for _, u := range users {
		if err := s.alertFollower(ctx, u, alerts); err != nil {
			logger.GetLogger().ErrorCtx(ctx, "looking for new jobs for user %s failed: %s", u.UserId, err.Message)
		}
	}

	return nil
}

func (s *discoverService) alertFollower(ctx context.Context, u entity.NotificationSettings, alerts Alerts) httperror.AppError {
	until := s.now().Add(-settleTime)
	since := until.Add(-hoursPerDay * time.Hour) // the first look
	if u.FollowedCheckedAt != nil {
		since = *u.FollowedCheckedAt
	}
	access, err := s.plans.Access(ctx, u.UserId)
	if err != nil {
		return err
	}
	if !access.Has(featureenum.FOLLOWS) || !access.Has(featureenum.ALERT_DETAILS) { // followed on a plan that ended
		return s.repo.CompanyFollowRepository.Checked(ctx, u.UserId, until, nil)
	}
	p, _, ready, err := s.person(ctx, u.UserId)
	if err != nil || !ready {
		return err
	}
	briefs, err := s.repo.JobRepository.Discover(ctx, repository.JobFilter{
		FollowedBy: u.UserId, NewSince: since, NewUntil: until, IndiaOnly: true,
	}, nil)
	if err != nil {
		return err
	}

	fits, seen := []scored{}, map[string]bool{}
	for _, b := range briefs {
		sc := p.score(b)
		if sc.total < s.settings.AlertMinFit || seen[b.DedupHash] {
			continue
		}
		seen[b.DedupHash] = true
		fits = append(fits, scored{JobBrief: b, score: sc})
	}
	slices.SortFunc(fits, func(a, b scored) int { return cmp.Or(cmp.Compare(b.total, a.total), cmp.Compare(a.Id, b.Id)) })

	text, err := s.alertText(ctx, fits)
	if err != nil {
		return err
	}

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if text != "" {
			if err := alerts.FollowedJobs(ctx, u.UserId, text, tx); err != nil {
				return err
			}
		}

		return s.repo.CompanyFollowRepository.Checked(ctx, u.UserId, until, tx)
	})
}

func (s *discoverService) alertText(ctx context.Context, fits []scored) (string, httperror.AppError) {
	if len(fits) == 0 {
		return "", nil
	}
	named := fits[:min(len(fits), s.settings.AlertJobs)]
	ids := []string{}
	for _, f := range named {
		ids = append(ids, f.CompanyId)
	}
	companies, err := s.repo.CompanyRepository.GetByIds(ctx, ids, nil)
	if err != nil {
		return "", err
	}
	names := map[string]string{}
	for _, c := range companies {
		names[c.ID] = c.Name
	}

	lines := []string{"New at companies you follow:"}
	for _, f := range named {
		lines = append(lines, "", fmt.Sprintf("%s, %s (fit %d)", f.Title, names[f.CompanyId], f.total), s.settings.WebBaseURL+"/jobs/"+f.Id)
	}
	if more := len(fits) - len(named); more > 0 {
		lines = append(lines, "", fmt.Sprintf("and %d more: %s/jobs?view=following&sort=new", more, s.settings.WebBaseURL))
	}

	return strings.Join(lines, "\n"), nil
}

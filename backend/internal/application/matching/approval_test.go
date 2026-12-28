package matching

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type savedMatch struct {
	repository.UserJobMatchRepository
	match entity.UserJobMatch
}

func (s *savedMatch) Save(_ context.Context, m entity.UserJobMatch, _ *gorm.DB) (entity.UserJobMatch, httperror.AppError) {
	s.match = m
	return m, nil
}

// a re-match never undoes the user's approval, and never keeps an automatic one its search no longer allows
func TestReMatchKnowsWhoApproved(t *testing.T) {
	p := entity.SearchProfile{ApplyMode: applymodeenum.FULL_AUTO, MinMatchScore: 60}
	q, r := matchstatusenum.QUEUED, matchstatusenum.REVIEW
	for name, c := range map[string]struct {
		prior    entity.UserJobMatch
		floor    int
		noSalary bool
		want     matchstatusenum.MatchStatus
		approved bool
	}{
		"approved by the user, salary unknown":    {entity.UserJobMatch{Status: q, Score: 75, ApprovedByUser: true}, 60, true, q, true},
		"approved by the user, under the floor":   {entity.UserJobMatch{Status: q, Score: 70, ApprovedByUser: true}, 80, false, q, true},
		"queued by itself, the floor was raised":  {entity.UserJobMatch{Status: q, Score: 70}, 80, false, r, false},
		"queued by itself, still allowed":         {entity.UserJobMatch{Status: q, Score: 70}, 60, false, q, false},
		"approved once, stopped, matched again":   {entity.UserJobMatch{Status: matchstatusenum.CANCELLED, Score: 70, ApprovedByUser: true}, 80, false, r, false},
		"stopped, then the search queues it anew": {entity.UserJobMatch{Status: matchstatusenum.CANCELLED, Score: 70, ApprovedByUser: true}, 60, false, q, false},
	} {
		p.MinMatchScore = c.floor
		store := &savedMatch{}
		s := &matchingService{settings: Settings{BotEnabled: true}, repo: repository.Repository{UserJobMatchRepository: store}}
		out := Outcome{Resume: &UsableResume{}, Score: ScoreResult{Total: 72}, Ctc: CtcResult{ForceReview: c.noSalary}}
		if err := s.saveMatch(context.Background(), nil, &Candidate{}, out, p, "u", c.prior, true, &[]string{}); err != nil {
			t.Fatal(err)
		}
		if store.match.Status != c.want || store.match.ApprovedByUser != c.approved {
			t.Errorf("%s: %s, approved %v", name, store.match.Status, store.match.ApprovedByUser)
		}
	}
}

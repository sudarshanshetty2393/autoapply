package matching

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// addMatch puts a job into the user's matches, waiting for review.
func (f *fixture) addMatch(t *testing.T, key string, score float64) entity.UserJobMatch {
	t.Helper()
	var resume entity.Resume
	must(t, f.tx.Where("user_id = ?", f.user.ID).First(&resume).Error)
	reason := "MatchCo pays well"
	m := entity.UserJobMatch{
		UserId: f.user.ID, JobId: f.jobs[key].ID, CompanyId: f.company.ID, ResumeId: resume.ID, ResumeVersionId: *resume.CurrentVersionId,
		SearchProfileId: f.profile.ID, Status: matchstatusenum.REVIEW, Score: score, DedupHash: key, StatusReason: &reason,
	}
	must(t, f.tx.Create(&m).Error)

	return m
}

func TestLockedMatchesTellNothing(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := t.Context()
	plantest.Give(t, f.tx, f.user.ID, planenum.FREE)
	f.svc.analyzer = &fitAnalyzer{}
	m := f.addMatch(t, "good", 90)

	silent := func(where string, response any) {
		t.Helper()
		raw, err := json.Marshal(response)
		must(t, err)
		for _, secret := range []string{"MatchCo", "Backend Engineer", "https://x", "GREENHOUSE", "Kafka", f.company.ID, f.jobs["good"].ID} {
			if strings.Contains(string(raw), secret) {
				t.Errorf("%s tells %q: %s", where, secret, raw)
			}
		}
	}
	list, err := f.svc.ListMatches(ctx, f.user.ID, ListMatchesRequest{})
	if err != nil || len(list.Matches) != 1 || !list.Matches[0].Locked {
		t.Fatalf("list %+v, %v", list, err)
	}
	silent("the list", list)
	d, err := f.svc.GetMatch(ctx, f.user.ID, m.ID)
	if err != nil || !d.Locked {
		t.Fatalf("detail %+v, %v", d, err)
	}
	silent("the page", d)
	if _, err := f.svc.ApproveMatch(ctx, f.user.ID, m.ID, ApproveRequest{}); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("approving a locked match: %v", err)
	}
	rejected, err := f.svc.RejectMatch(ctx, f.user.ID, m.ID)
	if err != nil || !rejected.Locked {
		t.Errorf("rejecting: %+v, %v", rejected, err)
	}
	silent("the rejected match", rejected)

	must(t, f.tx.Model(&m).Update("status", matchstatusenum.REVIEW).Error)
	d, err = f.svc.OpenMatch(ctx, f.user.ID, m.ID)
	if err != nil || d.Locked || d.Job.Title != "Backend Engineer" {
		t.Fatalf("opened %+v, %v", d, err)
	}
	if kinds := f.q.Kinds(); len(kinds) != 1 || kinds[0] != queue.KindFitReview || f.q.Opts[0].Priority != queue.PriorityUser {
		t.Errorf("an opened match must be reviewed next: %v", kinds)
	}
	if _, err := f.svc.ApproveMatch(ctx, f.user.ID, m.ID, ApproveRequest{}); err != nil {
		t.Errorf("approving an opened match: %v", err)
	}

	skipped, err := f.svc.ListSkipped(ctx, f.user.ID, ListSkippedRequest{})
	if err != nil || !skipped.Locked || len(skipped.Skipped) != 0 {
		t.Errorf("skipped jobs on Free: %+v, %v", skipped, err)
	}
}

func TestTheBestMatchesAreReviewedFirst(t *testing.T) {
	f := setup(t, applymodeenum.REVIEW_FIRST)
	ctx := t.Context()
	f.svc.analyzer = &fitAnalyzer{}
	f.svc.settings.FirstReviews = 2
	f.addMatch(t, "mumbai", 60)
	f.addMatch(t, "good", 90)
	f.addMatch(t, "java", 75)
	f.addMatch(t, "senior", 10) // under the search's minimum: never reviewed

	queued := func() []string {
		t.Helper()
		f.q.Jobs, f.q.Opts = nil, []*river.InsertOpts{}
		if err := f.svc.ReviewBest(ctx, f.user.ID); err != nil {
			t.Fatal(err.Message)
		}
		out := []string{}
		for i, j := range f.q.Jobs {
			for key, job := range f.jobs {
				if args, is := j.(queue.FitReviewArgs); is && args.JobId == job.ID {
					if f.q.Opts[i].Priority == queue.PriorityUser {
						key += " first"
					}
					out = append(out, key)
				}
			}
		}

		return out
	}
	if got := strings.Join(queued(), ", "); got != "good first, java first, mumbai" {
		t.Errorf("Pro: %s", got)
	}
	plantest.Give(t, f.tx, f.user.ID, planenum.FREE)
	if got := strings.Join(queued(), ", "); got != "good first, java first" { // the rest is kept for matches they open
		t.Errorf("Free: %s", got)
	}
}

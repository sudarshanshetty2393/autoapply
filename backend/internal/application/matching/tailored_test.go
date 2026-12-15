package matching

import (
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
)

func TestReMatchKeepsATailoredResumeOnlyForItsApproval(t *testing.T) {
	m := func(status matchstatusenum.MatchStatus, version string, state tailorstateenum.TailorState) entity.UserJobMatch {
		return entity.UserJobMatch{Status: status, ResumeVersionId: version, TailoredState: &state}
	}
	q, r := matchstatusenum.QUEUED, matchstatusenum.REVIEW
	for name, c := range map[string]struct {
		prior, now entity.UserJobMatch
		keep       bool
	}{
		"proposal, still in review":           {m(r, "v1", tailorstateenum.PROPOSED), m(r, "v1", ""), true},
		"proposal, queued by auto mode":       {m(r, "v1", tailorstateenum.PROPOSED), m(q, "v1", ""), false},
		"approved, still queued":              {m(q, "v1", tailorstateenum.READY), m(q, "v1", ""), true},
		"approved, resume switched":           {m(q, "v1", tailorstateenum.READY), m(q, "v2", ""), false},
		"stopped, then re-matched for review": {m(matchstatusenum.CANCELLED, "v1", tailorstateenum.READY), m(r, "v1", ""), false},
		"stopped, then re-queued by auto":     {m(matchstatusenum.CANCELLED, "v1", tailorstateenum.READY), m(q, "v1", ""), false},
		"rejected, back in review":            {m(matchstatusenum.REJECTED, "v1", tailorstateenum.PRINTING), m(r, "v1", ""), false},
	} {
		if got := keepsTailored(c.prior, c.now); got != c.keep {
			t.Errorf("%s: keep = %v, want %v", name, got, c.keep)
		}
	}
	if !keepsTailored(entity.UserJobMatch{Status: q}, entity.UserJobMatch{Status: r}) {
		t.Error("a match without a tailored resume has nothing to clear")
	}
}

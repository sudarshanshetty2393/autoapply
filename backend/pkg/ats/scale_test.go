package ats

import "testing"

func TestShownScoreNeverReachesTheCeilingPlusOne(t *testing.T) {
	sc := Scale{Max: 86, StrongFrom: 75, AlmostFrom: 60}
	for raw, want := range map[int]struct {
		score   int
		verdict string
	}{
		100: {86, VerdictStrong}, 94: {81, VerdictStrong}, 87: {75, VerdictStrong}, 78: {67, VerdictAlmost},
		70: {60, VerdictAlmost}, 69: {59, VerdictNeedsWork}, 0: {0, VerdictNeedsWork},
	} {
		got := Report{Score: raw}.Shown(sc)
		if got.Score != want.score || got.Verdict != want.verdict || got.MaxScore != 86 {
			t.Errorf("raw %d shown as %d %s, want %d %s", raw, got.Score, got.Verdict, want.score, want.verdict)
		}
	}
	// the order of two resumes is kept: scaling, not clipping
	if (Report{Score: 99}).Shown(sc).Score <= (Report{Score: 90}).Shown(sc).Score {
		t.Error("a better resume no longer shows a higher score")
	}
}

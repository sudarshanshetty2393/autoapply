package ats

import "math"

// Verdicts, from the shown score.
const (
	VerdictStrong    = "STRONG"     // strong for ATS
	VerdictAlmost    = "ALMOST"     // almost there
	VerdictNeedsWork = "NEEDS_WORK" // needs work
)

// Scale is how a score is shown. No check can be certain, so the checker's 0-100 is scaled down to Max (a perfect
// check shows Max, never 100); the verdict comes from the shown score.
type Scale struct {
	Max        int
	StrongFrom int
	AlmostFrom int
}

// Shown is the report as the user sees it: the score scaled to the ceiling, with its verdict. The stored report
// keeps the checker's own score, so a new ceiling applies to every report at once.
func (r Report) Shown(s Scale) Report {
	if s.Max <= 0 || s.Max > percent {
		s.Max = percent
	}
	r.Score = int(math.Round(float64(r.Score) * float64(s.Max) / percent))
	r.MaxScore = s.Max
	switch {
	case r.Score >= s.StrongFrom:
		r.Verdict = VerdictStrong
	case r.Score >= s.AlmostFrom:
		r.Verdict = VerdictAlmost
	default:
		r.Verdict = VerdictNeedsWork
	}

	return r
}

// Package experiencebandenum: how much experience a person has, as they pick it in their search. A band sets the
// years range jobs may ask for and the title levels they see: a fresher never sees Senior, Lead or Manager jobs.
package experiencebandenum

import "github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"

type ExperienceBand string

const (
	FRESHER ExperienceBand = "FRESHER" // 0-1 years
	JUNIOR  ExperienceBand = "JUNIOR"  // 1-3 years
	MID     ExperienceBand = "MID"     // 3-6 years
	SENIOR  ExperienceBand = "SENIOR"  // 6+ years
)

var ExperienceBandEnumMap = map[string]ExperienceBand{
	"FRESHER": FRESHER,
	"JUNIOR":  JUNIOR,
	"MID":     MID,
	"SENIOR":  SENIOR,
}

// Ordered lists the bands from least to most experience.
var Ordered = []ExperienceBand{FRESHER, JUNIOR, MID, SENIOR}

// Years is the range of required experience a band accepts: a job asking for at most MaxYears minimum passes.
// The ranges overlap a little on purpose, since "2-4 years" jobs regularly hire someone with 2.
func (b ExperienceBand) Years() (minYears int, maxYears int) {
	switch b {
	case FRESHER:
		return 0, juniorFrom
	case JUNIOR:
		return juniorFrom, midFrom
	case MID:
		return midFrom, seniorFrom
	default:
		return seniorFrom, maxYears40
	}
}

// band edges in years
const (
	juniorFrom = 1
	midFrom    = 3
	seniorFrom = 6
	maxYears40 = 40
)

// Levels are the title levels a band sees. A title with no level word (UNKNOWN) always passes: its experience
// requirement decides. Internships only when asked for.
func (b ExperienceBand) Levels(internships bool) []jobtitle.Level {
	var levels []jobtitle.Level
	switch b {
	case FRESHER:
		levels = []jobtitle.Level{jobtitle.JUNIOR}
	case JUNIOR:
		levels = []jobtitle.Level{jobtitle.JUNIOR, jobtitle.MID}
	case MID:
		levels = []jobtitle.Level{jobtitle.MID, jobtitle.SENIOR}
	default:
		levels = []jobtitle.Level{jobtitle.SENIOR, jobtitle.STAFF, jobtitle.MANAGER}
	}
	if internships {
		levels = append(levels, jobtitle.INTERN)
	}

	return append(levels, jobtitle.UNKNOWN)
}

// ForYears is the band for a number of years of experience (from a resume).
func ForYears(years float64) ExperienceBand {
	switch {
	case years < juniorFrom:
		return FRESHER
	case years < midFrom:
		return JUNIOR
	case years < seniorFrom:
		return MID
	default:
		return SENIOR
	}
}

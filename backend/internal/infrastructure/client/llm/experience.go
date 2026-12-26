package llm

import (
	"regexp"
	"strconv"
)

var (
	rangeYears   = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:-|–|to)\s*(\d{1,2})\s*\+?\s*(?:years?|yrs?)`)
	plusYears    = regexp.MustCompile(`(?i)(\d{1,2})\s*\+\s*(?:years?|yrs?)`)
	minimumYears = regexp.MustCompile(`(?i)(?:minimum|at least|min\.?|over|more than)\s*(?:of\s*)?(\d{1,2})\s*(?:years?|yrs?)`)
	plainYears   = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:years?|yrs?)\s+(?:of\s+)?(?:\w+\s+){0,3}experience`)
)

const maxYears = 40

// ParseExperience reads "1-3 years", "3+ years", "minimum 2 years" or "5 years of
// experience" from text. Returns nil for parts that aren't stated.
func ParseExperience(text string) (*int, *int) {
	if m := rangeYears.FindStringSubmatch(text); m != nil {
		lo, hi := atoi(m[1]), atoi(m[2])
		if lo <= hi && hi <= maxYears {
			return &lo, &hi
		}
	}

	for _, re := range []*regexp.Regexp{plusYears, minimumYears, plainYears} {
		if m := re.FindStringSubmatch(text); m != nil {
			if lo := atoi(m[1]); lo <= maxYears {
				return &lo, nil
			}
		}
	}

	return nil, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

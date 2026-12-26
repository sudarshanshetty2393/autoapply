package matching

import (
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
)

// Salary levels used by the band table.
const (
	LevelSDE1   = "SDE-1"
	LevelSDE2   = "SDE-2"
	LevelSenior = "SENIOR"
	LevelStaff  = "STAFF"

	lakh          = 100000
	sde2MaxYears  = 4
	monthsPerYear = 12
	hoursPerYear  = 2080
	weeksPerYear  = 52
	daysPerYear   = 260
)

var (
	levelPatterns = []struct {
		level   string
		pattern *regexp.Regexp
	}{
		{LevelStaff, regexp.MustCompile(`(?i)\b(staff|principal|architect|distinguished)\b`)},
		{LevelSenior, regexp.MustCompile(`(?i)\b(senior|sr\.?|lead|iii|sde[\s-]?3|engineer[\s-]?3)\b`)},
		{LevelSDE2, regexp.MustCompile(`(?i)\b(ii|sde[\s-]?2|engineer[\s-]?2)\b`)},
		{LevelSDE1, regexp.MustCompile(`(?i)\b(i|sde[\s-]?1|engineer[\s-]?1|junior|jr\.?|associate|graduate|new grad|entry)\b`)},
	}

	seniorityLevels = map[string]string{
		llm.SeniorityIntern: LevelSDE1, llm.SeniorityJunior: LevelSDE1, llm.SeniorityMid: LevelSDE2,
		llm.SenioritySenior: LevelSenior, llm.SeniorityStaff: LevelStaff, llm.SeniorityManager: LevelStaff,
	}
)

// LevelFor picks the salary level from the title, then the analysed seniority,
// then the experience asked for; SDE-2 when nothing says otherwise.
func LevelFor(title string, analysis *entity.JDAnalysis, minYears *int) string {
	for _, l := range levelPatterns {
		if l.pattern.MatchString(title) {
			return l.level
		}
	}

	if analysis != nil {
		if level, ok := seniorityLevels[analysis.Seniority]; ok {
			return level
		}
	}

	if minYears != nil {
		switch {
		case *minYears <= 1:
			return LevelSDE1
		case *minYears <= sde2MaxYears:
			return LevelSDE2
		default:
			return LevelSenior
		}
	}

	return LevelSDE2
}

// ListedLpa converts a listed salary to yearly lakhs of INR. ok is false when the
// currency or period can't be converted.
func ListedLpa(job entity.Job, usdToInr float64) (low float64, high float64, ok bool) {
	if job.SalaryMax == nil && job.SalaryMin == nil {
		return 0, 0, false
	}

	rate := 0.0
	currency := ""
	if job.SalaryCurrency != nil {
		currency = strings.ToUpper(*job.SalaryCurrency)
	}

	switch currency {
	case "INR":
		rate = 1
	case "USD":
		rate = usdToInr
	default:
		return 0, 0, false
	}

	perYear := 1.0
	period := ""
	if job.SalaryPeriod != nil {
		period = strings.ToUpper(*job.SalaryPeriod)
	}

	switch {
	case strings.Contains(period, "MONTH"):
		perYear = monthsPerYear
	case strings.Contains(period, "HOUR"):
		perYear = hoursPerYear
	case strings.Contains(period, "WEEK"):
		perYear = weeksPerYear
	case strings.Contains(period, "DAY"):
		perYear = daysPerYear
	case period != "" && !strings.Contains(period, "YEAR"): // one-time, per quarter…
		return 0, 0, false
	}

	convert := func(v *float64) float64 {
		if v == nil {
			return 0
		}
		return *v * rate * perYear / lakh
	}

	low, high = convert(job.SalaryMin), convert(job.SalaryMax)
	if high == 0 {
		high = low
	}
	if low == 0 {
		low = high
	}

	return low, high, true
}

// CtcResult is the CTC filter's view of a job.
type CtcResult struct {
	EstimateLpa *float64
	Source      ctcsourceenum.CtcSource
	Level       string
	ForceReview bool
}

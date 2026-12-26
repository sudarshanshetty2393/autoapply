package source

import "strings"

// Pay periods, as stored with a job.
const (
	PeriodYear    = "YEAR"
	PeriodMonth   = "MONTH"
	PeriodWeek    = "WEEK"
	PeriodDay     = "DAY"
	PeriodHour    = "HOUR"
	PeriodUnknown = "OTHER" // one-time, per quarter, twice a month…: not comparable
)

// SalaryPeriod turns a board's own words ("per-year-salary", "1 MONTH") into one of the periods; "" stays "".
func SalaryPeriod(raw string) string {
	p := strings.ToUpper(strings.TrimSpace(raw))
	if p == "" || p == "NONE" {
		return ""
	}
	for _, odd := range []string{"BI-", "BI_", "SEMI", "HALF", "QUARTER", "0.5", "2 ", "3 ", "6 "} {
		if strings.Contains(p, odd) {
			return PeriodUnknown
		}
	}
	for _, k := range [][2]string{
		{"YEAR", PeriodYear},
		{"ANNUAL", PeriodYear},
		{"MONTH", PeriodMonth},
		{"WEEK", PeriodWeek},
		{"DAY", PeriodDay},
		{"DAILY", PeriodDay},
		{"HOUR", PeriodHour},
	} {
		if strings.Contains(p, k[0]) {
			return k[1]
		}
	}

	return PeriodUnknown
}

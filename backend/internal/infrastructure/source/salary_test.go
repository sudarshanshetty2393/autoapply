package source

import "testing"

func TestSalaryPeriod(t *testing.T) {
	for raw, want := range map[string]string{
		"": "", "NONE": "", "YEAR": "YEAR", "1 YEAR": "YEAR", "per-year-salary": "YEAR", "per-month-salary": "MONTH", "per-day-wage": "DAY",
		"per-hour-wage": "HOUR", "per-week-salary": "WEEK", "one-time": "OTHER", "per-quarter-salary": "OTHER", "bi-month-salary": "OTHER",
		"half-year-salary": "OTHER", "2 WEEK": "OTHER",
	} {
		if got := SalaryPeriod(raw); got != want {
			t.Errorf("%q: %q, want %q", raw, got, want)
		}
	}
}

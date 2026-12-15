package resumedoc

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	monthYear = regexp.MustCompile(`(?i)^(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?,?\s*'?(\d{2}|\d{4})$`)
	numeric   = regexp.MustCompile(`^(\d{1,2})\s*[/.-]\s*(\d{2}|\d{4})$`)
	yearOnly  = regexp.MustCompile(`^(19|20)\d{2}$`)
	ongoing   = regexp.MustCompile(`(?i)^(present|current|currently|now|till date|to date|ongoing|today)$`)
	months    = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
)

const (
	monthsInYear = 12
	century      = 2000
	twoDigits    = 2
)

// NormalizeDate writes a resume date one way: "Jun 2023", "2023" or "Present". A date it can't read is kept as
// written, so nothing the candidate wrote is lost.
func NormalizeDate(d string) string {
	d = strings.TrimSpace(d)
	switch {
	case d == "":
		return ""
	case ongoing.MatchString(d):
		return "Present"
	case yearOnly.MatchString(d):
		return d
	}
	if m := monthYear.FindStringSubmatch(d); m != nil {
		return monthName(strings.ToLower(m[1])) + " " + fullYear(m[2])
	}
	if m := numeric.FindStringSubmatch(d); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= monthsInYear {
			return months[n-1] + " " + fullYear(m[2])
		}
	}

	return d
}

// NormalizeDates writes every date in the doc the same way.
func (d *Doc) NormalizeDates() {
	for i := range d.Experience {
		d.Experience[i].Start, d.Experience[i].End = NormalizeDate(d.Experience[i].Start), NormalizeDate(d.Experience[i].End)
	}
	for i := range d.Projects {
		d.Projects[i].Date = NormalizeDate(d.Projects[i].Date)
	}
	for i := range d.Education {
		d.Education[i].Start, d.Education[i].End = NormalizeDate(d.Education[i].Start), NormalizeDate(d.Education[i].End)
	}
}

func monthName(prefix string) string {
	for _, m := range months {
		if strings.HasPrefix(prefix, strings.ToLower(m)) {
			return m
		}
	}

	return prefix
}

func fullYear(y string) string {
	if len(y) == twoDigits {
		n, _ := strconv.Atoi(y)
		return strconv.Itoa(century + n)
	}

	return y
}

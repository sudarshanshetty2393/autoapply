package pdftext

import (
	"regexp"
	"unicode"
)

const minPhoneDigits = 10

var (
	emailLike = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}`)
	phoneRun  = regexp.MustCompile(`\+?\d[\d\s().-]{8,}\d`)
	yearRange = regexp.MustCompile(`^\(?\s*(19|20)\d{2}\s*\)?\s*[-–—/]\s*\(?\s*(19|20)\d{2}\s*\)?$`)
)

// HasEmail reports whether the text holds an email address.
func HasEmail(s string) bool { return emailLike.MatchString(s) }

// HasPhone reports whether the text holds a phone number: a run of at least ten digits (spaces, dots, dashes and
// brackets allowed between them). Year ranges such as "2019 - 2023" are not phone numbers.
func HasPhone(s string) bool {
	for _, run := range phoneRun.FindAllString(s, -1) {
		if yearRange.MatchString(run) {
			continue
		}
		digits := 0
		for _, r := range run {
			if unicode.IsDigit(r) {
				digits++
			}
		}
		if digits >= minPhoneDigits {
			return true
		}
	}

	return false
}

// HasContact reports whether the text holds an email address or a phone number.
func HasContact(s string) bool { return HasEmail(s) || HasPhone(s) }

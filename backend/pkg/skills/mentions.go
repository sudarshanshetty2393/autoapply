package skills

import "strings"

const shortName = 3

// Mentions reports whether text names the skill as written, as whole words. Suggest is careful with names that are also
// ordinary words ("Go using…" isn't counted) and knows only the dictionary; this is for a skill already known to be meant.
// Short names must match in case ("Go", not "go"), and one letter alone is never enough.
func Mentions(text string, skill string) bool {
	if len(skill) < 2 { //nolint:mnd // "C", "R"
		return false
	}
	if len(skill) > shortName {
		text, skill = asciiLower(text), asciiLower(skill)
	}
	for from := 0; ; {
		i := strings.Index(text[from:], skill)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(skill)
		if isWholeWord(text, start, end) {
			return true
		}
		from = end
	}
}

package matching

import (
	"regexp"
	"strings"
)

// hasWord is a case-insensitive whole-word check ("Senior" matches "Senior Engineer", not "Seniority").
func hasWord(text string, word string) bool {
	pattern := `(?i)(^|[^a-z0-9])` + regexp.QuoteMeta(strings.TrimSpace(word)) + `($|[^a-z0-9])`
	return regexp.MustCompile(pattern).MatchString(text)
}

func lowerSet(values []string) map[string]bool {
	set := map[string]bool{}
	for _, v := range values {
		set[strings.ToLower(strings.TrimSpace(v))] = true
	}

	return set
}

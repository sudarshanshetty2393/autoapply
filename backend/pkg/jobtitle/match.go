package jobtitle

import (
	"regexp"
	"strings"
)

// synonyms are rewritten to one canonical form before titles are compared, longest first, so "Backend Developer"
// matches "Back-end Engineer" and "SDE" matches "Software Development Engineer".
var synonyms = []struct {
	pattern *regexp.Regexp
	to      string
}{
	{regexp.MustCompile(`\b(software development engineer|software dev engineer|software engineer|software developer|` +
		`software programmer|sde|swe|member of technical staff|mts)\b`), "software engineer"},
	{regexp.MustCompile(`\bfront end\b`), "frontend"},
	{regexp.MustCompile(`\bback end\b`), "backend"},
	{regexp.MustCompile(`\bfull stack\b`), "fullstack"},
	{regexp.MustCompile(`\bdev ops\b`), "devops"},
	{regexp.MustCompile(`\bsite reliability engineer\b`), "sre"},
	{regexp.MustCompile(`\bquality assurance\b`), "qa"},
	{regexp.MustCompile(`\bmachine learning\b`), "ml"},
	{regexp.MustCompile(`\bartificial intelligence\b`), "ai"},
	{regexp.MustCompile(`\buser experience\b`), "ux"},
	{regexp.MustCompile(`\buser interface\b`), "ui"},
	{regexp.MustCompile(`\b(developer|dev|programmer)\b`), "engineer"},
	{regexp.MustCompile(`\b(ios|android)\b`), "mobile"},
}

// levelWords never count when comparing titles: the level is read separately (LevelOf)
var levelWords = map[string]bool{
	"senior": true, "sr": true, "junior": true, "jr": true, "associate": true, "graduate": true, "trainee": true,
	"entry": true, "level": true, "i": true, "ii": true, "iii": true, "iv": true, "1": true, "2": true, "3": true, "4": true,
}

// Canonical rewrites a title or role phrase into its comparable words: lowercased, punctuation removed, synonyms
// joined, level words dropped. "Sr. Back-End Developer II" → "backend engineer".
func Canonical(s string) string {
	t := normalize(s)
	for _, syn := range synonyms {
		t = syn.pattern.ReplaceAllString(t, syn.to)
	}

	words := strings.Fields(t)
	kept := words[:0]
	for _, w := range words {
		if !levelWords[w] {
			kept = append(kept, w)
		}
	}

	return strings.Join(kept, " ")
}

// Matches reports whether a job title is the role a person typed: every word of the role (after Canonical) appears
// in the title as a whole word. "Software Engineer" matches "SDE II - Payments" and "Software Developer, Backend";
// "UI Engineer" doesn't match "GUI Engineer".
func Matches(title string, role string) bool {
	want := strings.Fields(Canonical(role))
	if len(want) == 0 {
		return false
	}

	have := map[string]bool{}
	for _, w := range strings.Fields(Canonical(title)) {
		have[w] = true
	}
	for _, w := range want {
		if !have[w] {
			return false
		}
	}

	return true
}

// HasWord reports whether the title contains the word or phrase as whole words ("QA" in "QA Engineer", not in
// "Aqua"), for "never show titles with" lists.
func HasWord(title string, word string) bool {
	w := normalize(word)
	if w == "" {
		return false
	}

	return strings.Contains(" "+normalize(title)+" ", " "+w+" ")
}

// Package skills holds the built-in skills dictionary (tech and business roles): canonical names,
// aliases, and a matcher that suggests skills found in free text.
package skills

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

//go:embed skills.json
var skillsJSON []byte

type Skill struct {
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Aliases  []string `json:"aliases"`
	// Strict spellings match case-sensitively and only when not followed by a
	// lowercase word, so "Go," or "Go (Gin)" match but "go to" does not.
	Strict []string `json:"strict,omitempty"`
}

type Dictionary struct {
	skills   []Skill
	byLookup map[string]string
	patterns []pattern
}

type pattern struct {
	name   string
	re     *regexp.Regexp
	strict bool
}

var (
	defaultDict *Dictionary
	loadOnce    sync.Once
)

// Default returns the embedded dictionary, parsed once.
func Default() *Dictionary {
	loadOnce.Do(func() {
		var list []Skill
		if err := json.Unmarshal(skillsJSON, &list); err != nil {
			panic("skills: invalid embedded skills.json: " + err.Error())
		}
		defaultDict = New(list)
	})

	return defaultDict
}

func New(list []Skill) *Dictionary {
	d := &Dictionary{skills: list, byLookup: map[string]string{}}

	for _, s := range list {
		d.byLookup[strings.ToLower(s.Name)] = s.Name

		// a skill with strict spellings (Go, C, R) matches its name only strictly
		if len(s.Strict) == 0 {
			d.patterns = append(d.patterns, pattern{name: s.Name, re: wordPattern(s.Name, false)})
		}

		for _, a := range s.Aliases {
			d.byLookup[strings.ToLower(a)] = s.Name
			d.patterns = append(d.patterns, pattern{name: s.Name, re: wordPattern(a, false)})
		}

		for _, st := range s.Strict {
			d.patterns = append(d.patterns, pattern{name: s.Name, re: wordPattern(st, true), strict: true})
		}
	}

	return d
}

// wordPattern finds term; whole-word boundaries are checked by isWholeWord.
func wordPattern(term string, caseSensitive bool) *regexp.Regexp {
	flags := "(?i)"
	if caseSensitive {
		flags = ""
	}

	return regexp.MustCompile(flags + regexp.QuoteMeta(term))
}

// isWholeWord reports whether text[start:end] is not part of a longer word, so
// "java" does not match inside "javascript" and "c" not inside "c++".
func isWholeWord(text string, start int, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(text[:start])
		if isWordRune(r) {
			return false
		}
	}

	if end < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end:])
		if isWordRune(r) {
			return false
		}
	}

	return true
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#'
}

// Normalize returns the dictionary's spelling for a known skill or alias
// ("golang" → "Go"), or the trimmed input when the skill is unknown.
func (d *Dictionary) Normalize(skill string) string {
	trimmed := strings.Join(strings.Fields(skill), " ")
	if name, ok := d.byLookup[strings.ToLower(trimmed)]; ok {
		return name
	}

	return trimmed
}

// Suggest returns the skills mentioned in text, most frequent first. When matches
// overlap ("Spring Boot" and "Spring"), only the longest one counts.
func (d *Dictionary) Suggest(text string, limit int) []string {
	type span struct {
		start, end int
		name       string
	}

	var spans []span

	for _, p := range d.patterns {
		for _, m := range p.re.FindAllStringIndex(text, -1) {
			if !isWholeWord(text, m[0], m[1]) {
				continue
			}
			if p.strict && followedByLowercaseWord(text, m[1]) {
				continue
			}
			spans = append(spans, span{start: m[0], end: m[1], name: p.name})
		}
	}

	sort.SliceStable(spans, func(i, j int) bool {
		return spans[i].end-spans[i].start > spans[j].end-spans[j].start
	})

	taken := make([]bool, len(text))
	counts := map[string]int{}

	for _, sp := range spans {
		overlaps := false
		for i := sp.start; i < sp.end; i++ {
			if taken[i] {
				overlaps = true
				break
			}
		}
		if overlaps {
			continue
		}
		for i := sp.start; i < sp.end; i++ {
			taken[i] = true
		}
		counts[sp.name]++
	}

	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}

	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})

	if limit > 0 && len(names) > limit {
		names = names[:limit]
	}

	return names
}

// CategoryOf returns the dictionary category of a skill name or alias ("" if unknown).
func (d *Dictionary) CategoryOf(skill string) string {
	name := d.Normalize(skill)
	for _, s := range d.skills {
		if s.Name == name {
			return s.Category
		}
	}

	return ""
}

// Search finds skills whose name or alias contains q (case-insensitive).
func (d *Dictionary) Search(q string, limit int) []Skill {
	q = strings.ToLower(strings.TrimSpace(q))
	result := []Skill{}

	for _, s := range d.skills {
		if q == "" || strings.Contains(strings.ToLower(s.Name), q) || containsAlias(s.Aliases, q) {
			result = append(result, s)
		}
		if limit > 0 && len(result) == limit {
			break
		}
	}

	return result
}

func containsAlias(aliases []string, q string) bool {
	for _, a := range aliases {
		if strings.Contains(strings.ToLower(a), q) {
			return true
		}
	}

	return false
}

// followedByLowercaseWord reports whether text after pos is " <lowercase letter>".
func followedByLowercaseWord(text string, pos int) bool {
	rest := []rune(text[pos:])
	if len(rest) < 2 || rest[0] != ' ' {
		return false
	}

	return unicode.IsLower(rest[1])
}

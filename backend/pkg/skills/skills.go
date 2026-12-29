// Package skills holds the built-in skills dictionary (tech and business roles): canonical names,
// aliases, and a matcher that suggests skills found in free text.
package skills

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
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
	skills    []Skill
	byLookup  map[string]string
	oneLetter []pattern
	byStart   map[string][]pattern // by the term's first two letters, lower case
}

type pattern struct {
	name   string
	term   string // lower case, unless strict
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

// Skills lists every skill with its group. Not to be changed.
func (d *Dictionary) Skills() []Skill { return d.skills }

func New(list []Skill) *Dictionary {
	d := &Dictionary{skills: list, byLookup: map[string]string{}, byStart: map[string][]pattern{}}

	for _, s := range list {
		d.byLookup[strings.ToLower(s.Name)] = s.Name

		// a skill with strict spellings (Go, C, R) matches its name only strictly
		if len(s.Strict) == 0 {
			d.add(pattern{name: s.Name, term: asciiLower(s.Name)})
		}

		for _, a := range s.Aliases {
			d.byLookup[strings.ToLower(a)] = s.Name
			d.add(pattern{name: s.Name, term: asciiLower(a)})
		}

		for _, st := range s.Strict {
			d.add(pattern{name: s.Name, term: st, strict: true})
		}
	}

	return d
}

func (d *Dictionary) add(p pattern) {
	// a one-letter term is compared at every word that starts with its letter
	key := startKey(asciiLower(p.term))
	d.byStart[key] = append(d.byStart[key], p)
	if len(p.term) == 1 {
		d.oneLetter = append(d.oneLetter, p)
	}
}

// startingAt lists the terms that may start this text.
func (d *Dictionary) startingAt(lower string) []pattern {
	found := d.byStart[startKey(lower)]
	for _, p := range d.oneLetter {
		if len(lower) > 1 && lower[0] == asciiLower(p.term)[0] {
			return append(slices.Clone(found), d.oneLetter...)
		}
	}

	return found
}

// startKey is the first two bytes of a lower-case text.
func startKey(lower string) string {
	return lower[:min(len(lower), startKeyLen)]
}

const startKeyLen = 2

// asciiLower lower-cases A-Z only, so every byte keeps its place.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}

	return string(b)
}

// partOfAnotherTerm: the letter of a one-letter skill belongs to something else: "R&D", "C-level", "C.V.", "Series C".
func partOfAnotherTerm(text string, start int, end int) bool {
	if end-start != 1 {
		return false
	}
	before, after := text[:start], text[end:]
	if strings.HasPrefix(after, "&") || strings.HasSuffix(before, "&") || joinedLetter.MatchString(after) {
		return true
	}

	return lettered.MatchString(before[max(0, len(before)-letteredLen):])
}

const letteredLen = 12

var (
	joinedLetter = regexp.MustCompile(`^[-.’'][A-Za-z]`)
	lettered     = regexp.MustCompile(`(?i)\b(series|grade|tier|class|category|type|level|vitamin|plan|group|part|round|[a-z]\.)\s?$`)
)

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
	spans := d.find(text)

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

// span is one place a skill is named.
type span struct {
	start, end int
	name       string
}

func (d *Dictionary) find(text string) []span {
	// One pass over the text: a term can only start where a word does, and only the terms with the same first
	// two letters are compared there.
	var spans []span
	lower := asciiLower(text)
	afterWord := false

	for i, r := range text {
		starts := !afterWord
		afterWord = isWordRune(r)
		if !starts {
			continue
		}
		for _, p := range d.startingAt(lower[i:]) {
			end := i + len(p.term)
			if p.strict && !strings.HasPrefix(text[i:], p.term) || !p.strict && !strings.HasPrefix(lower[i:], p.term) {
				continue
			}
			if !isWholeWord(text, i, end) || p.strict && (followedByLowercaseWord(text, end) || partOfAnotherTerm(text, i, end)) {
				continue
			}
			spans = append(spans, span{start: i, end: end, name: p.name})
		}
	}

	return spans
}

package place

import (
	"strings"
	"unicode"
)

// token is one word of a location string.
type token struct {
	raw  string // as written, accents folded, dots and apostrophes dropped ("U.S." → "US", "Zürich" → "Zurich")
	word string // raw in lower case
}

// Shortest and longest capitalised codes read as places ("IN", "IND").
const (
	minCodeLen = 2
	maxCodeLen = 3
)

// accentFolds spells accented letters the way job boards that drop accents do.
var accentFolds = map[rune]string{
	'á': "a", 'à': "a", 'â': "a", 'ä': "a", 'ã': "a", 'å': "a", 'ā': "a", 'ą': "a", 'æ': "ae",
	'ç': "c", 'ć': "c", 'č': "c", 'ď': "d", 'đ': "d",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e", 'ē': "e", 'ę': "e", 'ě': "e",
	'í': "i", 'ì': "i", 'î': "i", 'ï': "i", 'ī': "i", 'ı': "i",
	'ł': "l", 'ñ': "n", 'ń': "n", 'ň': "n",
	'ó': "o", 'ò': "o", 'ô': "o", 'ö': "o", 'õ': "o", 'ø': "o", 'ō': "o", 'ő': "o", 'œ': "oe",
	'ř': "r", 'ś': "s", 'š': "s", 'ș': "s", 'ş': "s", 'ß': "ss", 'ț': "t", 'ţ': "t", 'ť': "t",
	'ú': "u", 'ù': "u", 'û': "u", 'ü': "u", 'ū': "u", 'ů': "u", 'ű': "u",
	'ý': "y", 'ÿ': "y", 'ź': "z", 'ż': "z", 'ž': "z",
}

// droppedInWords are marks removed without splitting the word around them ("D.C." is "DC", "Xi'an" is "Xian").
var droppedInWords = map[rune]bool{'.': true, '\'': true, '’': true, '`': true}

// tokenize splits s into words: runs of letters and digits, with accents folded. Every other character separates words.
func tokenize(s string) []token {
	var tokens []token
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			raw := b.String()
			tokens = append(tokens, token{raw: raw, word: strings.ToLower(raw)})
			b.Reset()
		}
	}
	for _, r := range s {
		switch {
		case droppedInWords[r]:
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteString(foldRune(r))
		default:
			flush()
		}
	}
	flush()
	return tokens
}

// foldRune spells r without its accent, keeping its case.
func foldRune(r rune) string {
	folded, ok := accentFolds[unicode.ToLower(r)]
	if !ok {
		return string(r)
	}
	if unicode.IsUpper(r) {
		return strings.ToUpper(folded)
	}
	return folded
}

// normalizeName is the form names are looked up by: lower-case words joined by single spaces.
func normalizeName(s string) string {
	tokens := tokenize(s)
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.word
	}
	return strings.Join(words, " ")
}

// isCode reports whether a word is written as a capitalised code ("IN", "USA"), which is how codes are told apart from
// ordinary words ("in", "Can").
func isCode(raw string) bool {
	if len(raw) < minCodeLen || len(raw) > maxCodeLen {
		return false
	}
	for _, r := range raw {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

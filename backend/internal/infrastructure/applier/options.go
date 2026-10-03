package applier

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	nonWord      = regexp.MustCompile(`[^a-z0-9+#.]+`)
	numberRe     = regexp.MustCompile(`\d+(\.\d+)?`)
	declineWords = regexp.MustCompile(`decline|prefer not|don.?t wish|do not wish|not to (say|disclose|answer|self)|rather not`)
	yesWords     = map[string]bool{"yes": true, "y": true, "true": true, "i do": true, "i am": true, "i will": true}
	noWords      = map[string]bool{"no": true, "n": true, "false": true, "i do not": true, "i am not": true, "i don't": true}
)

// rangeBounds is how many numbers make a range ("3-5").
const rangeBounds = 2

// DeclineValue asks PickOption for the "prefer not to say" option.
const DeclineValue = "PREFER_NOT_TO_SAY"

// NormalizeText lowercases and keeps only words, for comparing labels and options.
func NormalizeText(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// PickOption returns the option that means value, or false. It never guesses between
// unrelated options: no confident match means no answer.
func PickOption(options []string, value string) (string, bool) {
	want := NormalizeText(value)
	if want == "" || len(options) == 0 {
		return "", false
	}

	for _, o := range options {
		if NormalizeText(o) == want {
			return o, true
		}
	}

	if value == DeclineValue || declineWords.MatchString(want) {
		return firstMatching(options, func(o string) bool { return declineWords.MatchString(o) })
	}

	if yesWords[want] || noWords[want] {
		return pickYesNo(options, yesWords[want])
	}

	if n, err := strconv.ParseFloat(want, 64); err == nil {
		if o, ok := pickNumber(options, n); ok {
			return o, true
		}
	}

	return pickContaining(options, want)
}

func pickYesNo(options []string, yes bool) (string, bool) {
	prefix := "no"
	if yes {
		prefix = "yes"
	}

	return firstMatching(options, func(o string) bool {
		return o == prefix || strings.HasPrefix(o, prefix+" ") || (yes && yesWords[o]) || (!yes && noWords[o])
	})
}

// pickNumber handles ranges like "0-2 years", "3 to 5", "5+", "less than 1", "30 days".
func pickNumber(options []string, n float64) (string, bool) {
	best, bestUpper := "", math.Inf(1)

	for _, o := range options {
		low, high, ok := numberRange(NormalizeText(o))
		if !ok {
			continue
		}
		if n >= low && n <= high {
			return o, true
		}
		// single values ("30 days"): the smallest one at or above n
		if low == high && low >= n && low < bestUpper {
			best, bestUpper = o, low
		}
	}

	return best, best != ""
}

func numberRange(o string) (float64, float64, bool) {
	nums := numberRe.FindAllString(o, -1)
	if len(nums) == 0 {
		if strings.Contains(o, "immediate") {
			return 0, 0, true
		}
		return 0, 0, false
	}

	first, _ := strconv.ParseFloat(nums[0], 64)

	switch {
	case len(nums) >= rangeBounds:
		second, _ := strconv.ParseFloat(nums[1], 64)
		return first, second, true
	case strings.Contains(o, "+") || strings.Contains(o, "more") || strings.Contains(o, "above") || strings.Contains(o, "over"):
		return first, math.Inf(1), true
	case strings.Contains(o, "less") || strings.Contains(o, "under") || strings.Contains(o, "below") || strings.Contains(o, "up to"):
		return 0, first, true
	default:
		return first, first, true
	}
}

// pickContaining matches whole words: exactly one option containing value (or contained in it).
func pickContaining(options []string, want string) (string, bool) {
	var hits []string

	for _, o := range options {
		norm := NormalizeText(o)
		if norm == "" {
			continue
		}
		if containsWords(norm, want) || (len(norm) >= 3 && containsWords(want, norm)) {
			hits = append(hits, o)
		}
	}

	if len(hits) == 1 {
		return hits[0], true
	}

	return "", false
}

func containsWords(haystack string, needle string) bool {
	return strings.Contains(" "+haystack+" ", " "+needle+" ")
}

func firstMatching(options []string, match func(normalized string) bool) (string, bool) {
	for _, o := range options {
		if match(NormalizeText(o)) {
			return o, true
		}
	}

	return "", false
}

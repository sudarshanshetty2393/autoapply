package matching

import (
	"regexp"
	"strings"
)

var (
	nonWord     = regexp.MustCompile(`[^a-z0-9+#]+`)
	levelTokens = map[string]bool{"1": true, "2": true, "3": true, "i": true, "ii": true, "iii": true, "iv": true}

	cityAliases = map[string][]string{
		"bengaluru": {"bangalore"}, "bangalore": {"bengaluru"},
		"gurugram": {"gurgaon"}, "gurgaon": {"gurugram"},
		"mumbai": {"bombay", "navi mumbai"}, "chennai": {"madras"}, "kolkata": {"calcutta"},
		"delhi": {"new delhi", "ncr", "delhi ncr"}, "new delhi": {"delhi", "ncr"}, "noida": {"ncr", "delhi ncr"},
		"hyderabad": {"secunderabad"}, "pune": {"pimpri"},
	}

	remoteWords = regexp.MustCompile(`(?i)\b(remote|anywhere|work from home|wfh|distributed)\b`)
	indiaWords  = regexp.MustCompile(`(?i)\b(india|bengaluru|bangalore|hyderabad|pune|mumbai|chennai|delhi|` +
		`gurgaon|gurugram|noida|kolkata|apac|asia)\b`)
	foreignWords = regexp.MustCompile(`(?i)\b(us|usa|united states|u\.s\.|canada|uk|united kingdom|london|europe|eu|emea|` +
		`germany|berlin|france|paris|` +
		`netherlands|amsterdam|ireland|dublin|spain|madrid|poland|warsaw|singapore|australia|sydney|japan|tokyo|brazil|mexico|israel|` +
		`new york|san francisco|seattle|austin|toronto|vancouver|americas|latam|north america|portugal|lisbon|sweden|stockholm)\b`)
)

// words lowercases s and splits it into word tokens (keeping + and # for C++/C#).
func words(s string) []string {
	return strings.Fields(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// titleMatchesRole is true when every word of the role (ignoring level numbers like
// "1" or "II") appears in the title, or the title contains the role as typed.
func titleMatchesRole(title string, role string) bool {
	if strings.Contains(strings.ToLower(title), strings.ToLower(strings.TrimSpace(role))) {
		return true
	}

	titleWords := map[string]bool{}
	for _, w := range words(title) {
		titleWords[w] = true
	}

	required := 0
	for _, w := range words(role) {
		if levelTokens[w] {
			continue
		}
		required++
		if !titleWords[w] {
			return false
		}
	}

	return required > 0
}

// hasWord is a case-insensitive whole-word check ("Senior" matches "Senior Engineer", not "Seniority").
func hasWord(text string, word string) bool {
	pattern := `(?i)(^|[^a-z0-9])` + regexp.QuoteMeta(strings.TrimSpace(word)) + `($|[^a-z0-9])`
	return regexp.MustCompile(pattern).MatchString(text)
}

// locationMatches compares one wanted place with the job's location strings.
func locationMatches(wanted string, jobLocations []string, jobWorkMode string) bool {
	want := strings.ToLower(strings.TrimSpace(wanted))

	if remoteWords.MatchString(want) {
		return remoteForIndia(jobLocations, jobWorkMode)
	}

	candidates := append([]string{want}, cityAliases[want]...)
	for _, loc := range jobLocations {
		l := strings.ToLower(loc)
		for _, c := range candidates {
			if strings.Contains(l, c) {
				return true
			}
		}
	}

	return false
}

// remoteForIndia: the job is remote and not limited to another country.
func remoteForIndia(jobLocations []string, jobWorkMode string) bool {
	joined := strings.Join(jobLocations, " | ")

	if jobWorkMode != "REMOTE" && !remoteWords.MatchString(joined) {
		return false
	}

	if foreignWords.MatchString(joined) && !indiaWords.MatchString(joined) {
		return false
	}

	return true
}

func lowerSet(values []string) map[string]bool {
	set := map[string]bool{}
	for _, v := range values {
		set[strings.ToLower(strings.TrimSpace(v))] = true
	}

	return set
}

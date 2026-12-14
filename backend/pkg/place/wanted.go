package place

import (
	"regexp"
	"strings"
)

// WantKind is one kind of place a person can work.
type WantKind string

const (
	WantIndia       WantKind = "INDIA"        // anywhere in India (onsite, hybrid, or remote within India)
	WantCity        WantKind = "CITY"         // an Indian city: CITY:<key>
	WantRemoteIndia WantKind = "REMOTE_INDIA" // remote jobs open to people living in India
	WantCountry     WantKind = "COUNTRY"      // a country: COUNTRY:<code>
)

// Wanted is one place from a search: a kind, and the city key or country code it names.
type Wanted struct {
	Kind  WantKind
	Value string
}

// String is the stored token: INDIA, REMOTE_INDIA, CITY:bengaluru, COUNTRY:SG.
func (w Wanted) String() string {
	if w.Value == "" {
		return string(w.Kind)
	}

	return string(w.Kind) + ":" + w.Value
}

// ParseWanted reads a stored token; ok is false for anything that isn't a known place.
func ParseWanted(token string) (Wanted, bool) {
	kind, value, _ := strings.Cut(strings.TrimSpace(token), ":")
	switch WantKind(strings.ToUpper(kind)) {
	case WantIndia:
		return Wanted{Kind: WantIndia}, value == ""
	case WantRemoteIndia:
		return Wanted{Kind: WantRemoteIndia}, value == ""
	case WantCity:
		key := CityKey(value)
		return Wanted{Kind: WantCity, Value: key}, key != ""
	case WantCountry:
		code := countryCode(value)
		return Wanted{Kind: WantCountry, Value: code}, code != ""
	default:
		return Wanted{}, false
	}
}

// CleanWanted normalises a token as a person sent it ("city:Bangalore" → "CITY:bengaluru"); ok is false when it
// names no known place.
func CleanWanted(token string) (string, bool) {
	w, ok := ParseWanted(token)
	if !ok {
		return "", false
	}

	return w.String(), true
}

func countryCode(value string) string {
	v := strings.ToUpper(strings.TrimSpace(value))
	for _, c := range Countries() {
		if c.Code == v {
			return c.Code
		}
	}

	return ""
}

// Fits answers whether the job's place suits one wanted place. Unknown when the job doesn't say enough: a job in
// "India" for a city search, or a plain "Remote" for a remote-from-India search.
func (p Place) Fits(w Wanted) Answer {
	switch w.Kind {
	case WantIndia:
		switch {
		case p.InIndia(), p.Remote && p.RemoteFromIndia() == Yes && p.HasCountry("IN"):
			return Yes
		case len(p.Countries) == 0 && !p.Remote:
			return Unknown
		default:
			return No
		}
	case WantCity:
		switch {
		case p.HasCity(w.Value):
			return Yes
		case p.InIndia() && !p.namesIndianCity():
			return Unknown
		case len(p.Countries) == 0 && !p.Remote:
			return Unknown
		default:
			return No
		}
	case WantRemoteIndia:
		if !p.Remote {
			return No
		}
		return p.RemoteFromIndia()
	case WantCountry:
		switch {
		case p.HasCountry(w.Value):
			return Yes
		case len(p.Countries) == 0 && !p.Remote:
			return Unknown
		default:
			return No
		}
	default:
		return No
	}
}

// namesIndianCity: the job names at least one Indian city (so a city search can say no to it).
func (p Place) namesIndianCity() bool {
	for _, c := range IndiaCities() {
		if p.HasCity(c.Key) {
			return true
		}
	}

	return false
}

var (
	// a remote job that names no place often says in its description who can apply
	remoteLimited = regexp.MustCompile(`(?i)(must (be|reside|live)( located| based)? in (the )?(us|u\.s\.|usa|united states|uk|` +
		`united kingdom|canada|europe|eu)|(us|u\.s\.|united states) (work authori[sz]ation|citizens?hip|persons?)|` +
		`authori[sz]ed to work in (the )?(us|u\.s\.|united states|uk|canada)|remote[ ,(-]+(us|usa|u\.s\.|united states|` +
		`canada|uk|europe|emea|latam)( only)?\b|(within|across) (the )?(us|united states|canada|uk|europe|emea|` +
		`north america)\b|(est|pst|cst|mst|et|pt|ct) time ?zones?|eastern time|pacific time)`)
	remoteOpen = regexp.MustCompile(`(?i)(\bindia\b|anywhere in the world|work from anywhere|fully distributed|` +
		`\bworldwide\b|\bglobal(ly)? remote\b|\bapac\b|\basia[ -]pacific\b|\bany time ?zone\b|\bist\b)`)

	sponsorNo = regexp.MustCompile(`(?i)(not (able|able to|in a position to) (offer|provide|sponsor)|` +
		`(no|without|unable to (provide|offer)|cannot (provide|offer)|does not (provide|offer)|will not (provide|offer)) ` +
		`(visa |work )?(sponsorship|sponsor)|not (offer|provide|sponsor)[a-z ]{0,20}(visa|sponsorship)|` +
		`must (already )?(have|hold) (the )?(right|authori[sz]ation) to work|without (the need for )?(visa )?sponsorship)`)
	sponsorYes = regexp.MustCompile(`(?i)((visa|relocation) (sponsorship|support) (is |will be )?(available|provided|offered)|` +
		`(we|will|can|able to) (offer|provide|sponsor)[a-z ]{0,20}(visa|sponsorship|work permit)|` +
		`sponsorship (is )?available|relocation (package|assistance|support)( and| &)? visa)`)
)

// RemoteFromIndiaText reads a job description for who can take a remote job: No when it limits applicants to
// another country ("must be based in the US"), Yes when it is open to India or anywhere, else Unknown.
func RemoteFromIndiaText(jd string) Answer {
	switch {
	case remoteLimited.MatchString(jd):
		return No
	case remoteOpen.MatchString(jd):
		return Yes
	default:
		return Unknown
	}
}

// Sponsorship is what a job description says about a work visa.
type Sponsorship string

const (
	SponsorYes     Sponsorship = "YES"
	SponsorNo      Sponsorship = "NO"
	SponsorUnknown Sponsorship = "UNKNOWN"
)

// SponsorshipText reads a job description for visa sponsorship; "no sponsorship" wins over a vague yes.
func SponsorshipText(jd string) Sponsorship {
	switch {
	case sponsorNo.MatchString(jd):
		return SponsorNo
	case sponsorYes.MatchString(jd):
		return SponsorYes
	default:
		return SponsorUnknown
	}
}

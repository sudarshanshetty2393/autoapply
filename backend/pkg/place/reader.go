package place

import (
	"slices"
	"strings"
)

// set is a small set of strings.
type set map[string]bool

func (s set) add(v string) {
	if v != "" {
		s[v] = true
	}
}

func (s set) addAll(o set) {
	for v := range o {
		s[v] = true
	}
}

// sorted lists the set's members in order (nil when empty).
func (s set) sorted() []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, 0, len(s))
	for v := range s {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// entrySeparators split one location string into entries, each naming one place ("A | B", "A; B", "A • B").
const entrySeparators = "|;•\n"

// entry is what one place in a location string says. Codes and look-alike city names are settled only once the whole
// job has been read, because their reading depends on what else the job names.
type entry struct {
	countries set
	cities    set
	regions   set
	remote    bool
	anywhere  bool
	elsewhere bool     // names a place outside India the reader cannot pin to one country ("Remote - CA")
	context   set      // countries the entry names unambiguously
	codes     []string // capitalised codes with more than one reading
	maybe     []target // cities that count only if the context agrees (weak or needsIndia)
}

// splitEntries splits a location string into its entries.
func splitEntries(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(entrySeparators, r) })
}

// scanEntry reads the names and codes of one entry.
func scanEntry(s string) *entry {
	e := &entry{countries: set{}, cities: set{}, regions: set{}, context: set{}}
	tokens := tokenize(s)
	for i := 0; i < len(tokens); {
		if t, n := idx.longestName(tokens, i); n > 0 {
			e.addName(t)
			i += n
			continue
		}
		if raw := tokens[i].raw; isCode(raw) {
			e.addCode(raw)
		}
		i++
	}
	return e
}

// addName records a known name.
func (e *entry) addName(t target) {
	switch t.kind {
	case kindRemote:
		e.remote = true
	case kindAnywhere:
		e.anywhere = true
	case kindRegion:
		e.regions.add(t.region)
	case kindCity:
		if t.weak || t.needsIndia {
			e.maybe = append(e.maybe, t)
			return
		}
		e.cities.add(t.city)
		e.addCountry(t.country)
	case kindCountry, kindSubdivision:
		e.addCountry(t.country)
	}
}

// addCountry records a country the entry names unambiguously.
func (e *entry) addCountry(code string) {
	e.countries.add(code)
	e.context.add(code)
}

// addCode records a capitalised code: at once when it has a single plain reading ("US", "TX", "IND"), otherwise later.
func (e *entry) addCode(code string) {
	readings := idx.codes[code]
	if len(readings) == 0 {
		return
	}
	if len(readings) == 1 && !readings[0].contextOnly && !readings[0].aloneOnly {
		e.addCountry(readings[0].country)
		return
	}
	e.codes = append(e.codes, code)
}

// settle reads the entry's ambiguous codes and look-alike cities, given the countries the whole job names.
func (e *entry) settle(job set) {
	for _, code := range e.codes {
		e.settleCode(code, job)
	}
	for _, t := range e.maybe {
		if e.cityFits(t) {
			e.cities.add(t.city)
			e.countries.add(t.country)
		}
	}
}

// settleCode picks the reading of a code that fits what the entry names ("Indianapolis, IN" is Indiana,
// "IN - Bangalore" is India), then its look-alike cities ("Perth, WA" is Western Australia), then what the job names
// ("Remote - US | Remote - CA" is California). A code that fits none of them but sits among other countries is ignored
// ("REMOTE IN CANADA"). A code standing alone takes its one plain reading; "IN" alone is India; a code with several
// foreign readings marks the entry as elsewhere.
func (e *entry) settleCode(code string, job set) {
	readings := idx.codes[code]
	if r, ok := readingIn(readings, e.context); ok {
		e.countries.add(r.country)
		return
	}
	if len(e.context) > 0 {
		return
	}
	if r, ok := readingIn(readings, e.maybeCountries()); ok {
		e.countries.add(r.country)
		e.context.add(r.country)
		return
	}
	if r, ok := readingIn(readings, job); ok {
		e.countries.add(r.country)
		return
	}
	plain := plainReadings(readings)
	switch {
	case len(plain) == 1:
		e.countries.add(plain[0].country)
		e.regions.add(plain[0].region)
	case code == "IN":
		e.countries.add("IN")
	case len(plain) > 1:
		e.elsewhere = true
	}
}

// maybeCountries are the countries of the entry's look-alike cities.
func (e *entry) maybeCountries() set {
	out := set{}
	for _, t := range e.maybe {
		out.add(t.country)
	}
	return out
}

// readingIn finds a country reading of a code whose country is in ctx.
func readingIn(readings []codeTarget, ctx set) (codeTarget, bool) {
	for _, r := range readings {
		if r.country != "" && ctx[r.country] {
			return r, true
		}
	}
	return codeTarget{}, false
}

// plainReadings are the readings a code has with nothing else to go on.
func plainReadings(readings []codeTarget) []codeTarget {
	var out []codeTarget
	for _, r := range readings {
		if !r.contextOnly {
			out = append(out, r)
		}
	}
	return out
}

// cityFits reports whether a look-alike city counts: an Indian city needs India named too, a weak city needs no other
// country named.
func (e *entry) cityFits(t target) bool {
	if t.needsIndia {
		return e.context["IN"]
	}
	return len(e.context) == 0 || e.context[t.country]
}

// namesPlace reports whether the entry names any place at all.
func (e *entry) namesPlace() bool {
	return len(e.countries) > 0 || len(e.regions) > 0 || e.elsewhere
}

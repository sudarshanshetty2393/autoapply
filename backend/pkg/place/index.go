package place

import "strings"

// kind is what a name in the index stands for.
type kind int

const (
	kindCountry kind = iota
	kindSubdivision
	kindCity
	kindRegion
	kindRemote
	kindAnywhere
)

// target is what a name stands for.
type target struct {
	kind       kind
	country    string // the country it is in (countries, states, cities)
	region     string // the region (kindRegion)
	city       string // the city key (kindCity)
	weak       bool   // a city whose name other countries share (weakCities)
	needsIndia bool   // an Indian city that counts only next to India (indiaCitiesNeedingContext)
}

// codeTarget is one reading of a capitalised code: a country (by code, or by one of its states) or a region.
type codeTarget struct {
	country     string
	region      string
	contextOnly bool // read this way only when the string also names that country
	aloneOnly   bool // read this way only when the string names no country at all
}

// index holds every name and code the reader knows.
type index struct {
	names      map[string]target       // normalized name → what it stands for
	maxWords   int                     // the most words in a name
	codes      map[string][]codeTarget // capitalised code → its readings
	cityKeys   map[string]string       // normalized city name or alias → city key
	duplicates []string                // names two entries claim; the first entry keeps them
}

// idx is built once from the data tables.
var idx = buildIndex()

// buildIndex reads the data tables. Earlier tables win a shared name: remote words, regions, cities, states, then
// countries, so "Georgia" is the US state and "New York" the city.
func buildIndex() *index {
	ix := &index{names: map[string]target{}, codes: map[string][]codeTarget{}, cityKeys: map[string]string{}}
	for _, w := range anywhereWords {
		ix.addName(w, target{kind: kindAnywhere})
	}
	for _, w := range remoteWords {
		ix.addName(w, target{kind: kindRemote})
	}
	for region, names := range regionNames {
		for _, n := range strings.Split(names, "|") {
			ix.addName(n, target{kind: kindRegion, region: region})
		}
	}
	for code, region := range regionCodesAlone {
		ix.addCode(code, codeTarget{region: region, aloneOnly: true})
	}
	ix.addIndiaCities()
	ix.addWorldCities()
	ix.addSubdivisions()
	ix.addCountries()
	return ix
}

func (ix *index) addIndiaCities() {
	for _, c := range indiaCityTable {
		t := target{kind: kindCity, country: "IN", city: c.Key, needsIndia: indiaCitiesNeedingContext[c.Key]}
		ix.addCity(c.Name, t)
		for _, a := range c.Aliases {
			ix.addCity(a, t)
		}
	}
}

func (ix *index) addWorldCities() {
	for _, group := range worldCityTable {
		for _, city := range group.cities {
			names := strings.Split(city, "|")
			key := strings.ReplaceAll(normalizeName(names[0]), " ", "-")
			t := target{kind: kindCity, country: group.country, city: key, weak: weakCities[key]}
			for _, n := range names {
				ix.addCity(n, t)
			}
		}
	}
}

func (ix *index) addSubdivisions() {
	for _, group := range subdivisionTable {
		for _, sub := range group.subdivisions {
			code, names, hasCode := strings.Cut(sub, "=")
			if !hasCode {
				code, names = "", sub
			}
			for _, n := range strings.Split(names, "|") {
				ix.addName(n, target{kind: kindSubdivision, country: group.country})
			}
			if code != "" {
				// Indian and Australian state codes are also US state codes or country codes, and appear next to
				// the country's name anyway ("Patna, BR, India", "Perth, WA, Australia").
				contextOnly := group.country == "IN" || (group.country == "AU" && len(code) == minCodeLen)
				ix.addCode(code, codeTarget{country: group.country, contextOnly: contextOnly})
			}
		}
	}
}

func (ix *index) addCountries() {
	for _, c := range countryTable {
		t := target{kind: kindCountry, country: c.code}
		ix.addName(c.name, t)
		for _, a := range strings.Split(c.aliases, "|") {
			if a != "" {
				ix.addName(a, t)
			}
		}
		ix.addCode(c.code, codeTarget{country: c.code, contextOnly: contextOnlyCodes[c.code]})
		if c.alpha3 != "" {
			ix.addCode(c.alpha3, codeTarget{country: c.code})
		}
	}
	for code, country := range countryCodeExtras {
		ix.addCode(code, codeTarget{country: country})
	}
}

// addCity adds a city name and remembers its key for CityKey.
func (ix *index) addCity(name string, t target) {
	ix.addName(name, t)
	if n := normalizeName(name); n != "" {
		if _, taken := ix.cityKeys[n]; !taken {
			ix.cityKeys[n] = t.city
		}
	}
}

// addName adds a name; a name already taken by a different target stays with the first and is noted as a duplicate.
func (ix *index) addName(name string, t target) {
	n := normalizeName(name)
	if n == "" {
		return
	}
	if old, taken := ix.names[n]; taken {
		if old != t {
			ix.duplicates = append(ix.duplicates, n)
		}
		return
	}
	ix.names[n] = t
	if words := strings.Count(n, " ") + 1; words > ix.maxWords {
		ix.maxWords = words
	}
}

// addCode adds one reading of a capitalised code.
func (ix *index) addCode(code string, ct codeTarget) {
	for _, old := range ix.codes[code] {
		if old == ct {
			return
		}
	}
	ix.codes[code] = append(ix.codes[code], ct)
}

// longestName finds the longest known name starting at tokens[i] and returns what it stands for and how many words it
// spans (0 when no name starts there).
func (ix *index) longestName(tokens []token, i int) (target, int) {
	for n := min(ix.maxWords, len(tokens)-i); n > 0; n-- {
		words := make([]string, n)
		for j := range n {
			words[j] = tokens[i+j].word
		}
		if t, ok := ix.names[strings.Join(words, " ")]; ok {
			return t, n
		}
	}
	return target{}, 0
}

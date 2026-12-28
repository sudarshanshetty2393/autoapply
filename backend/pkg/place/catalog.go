package place

import (
	"slices"
	"strings"
)

// City is an Indian city users can choose.
type City struct {
	Key     string   // canonical key, e.g. "bengaluru"
	Name    string   // display name, e.g. "Bengaluru"
	State   string   // state or union territory
	Aliases []string // other names job strings use, e.g. "Bangalore"
}

// Country is a country users can choose.
type Country struct {
	Code string // ISO 3166-1 alpha-2
	Name string
}

// IndiaCities lists the Indian cities users can choose from, largest job markets first.
func IndiaCities() []City {
	out := make([]City, len(indiaCityTable))
	for i, c := range indiaCityTable {
		c.Aliases = slices.Clone(c.Aliases)
		out[i] = c
	}
	return out
}

// Countries lists the countries users can choose from: India first, then by name.
func Countries() []Country {
	out := make([]Country, 0, len(countryTable))
	for _, c := range countryTable {
		if c.code != countryIndia {
			out = append(out, Country{Code: c.code, Name: c.name})
		}
	}
	slices.SortFunc(out, func(a, b Country) int { return strings.Compare(normalizeName(a.Name), normalizeName(b.Name)) })
	return append([]Country{{Code: countryIndia, Name: "India"}}, out...)
}

// CityKey returns the canonical key for a typed city name or alias ("Bangalore" → "bengaluru", "NYC" → "new-york"),
// or "" when the city is not known.
func CityKey(name string) string {
	return idx.cityKeys[normalizeName(name)]
}

// CityLabel is the display name of a city key ("bengaluru" → "Bengaluru", "new-york" → "New York").
func CityLabel(key string) string {
	if i := slices.IndexFunc(indiaCityTable, func(c City) bool { return c.Key == key }); i >= 0 {
		return indiaCityTable[i].Name
	}
	words := strings.Split(key, "-")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}

	return strings.Join(words, " ")
}

// Package place reads a job's location strings ("Bengaluru, Karnataka, IND", "Remote - US", "San Francisco, CA |
// London") into structured places: the countries and cities they name, whether the job is remote, and where a remote
// job is open. Codes are read only as whole capitalised words and by what surrounds them, so "Indianapolis, IN" is
// Indiana while "IN - Bangalore" is India, and "Austin" never contains "US".
package place

import (
	"slices"
	"strings"
)

// workModeRemote is the work mode that makes a job remote whatever its location strings say.
const workModeRemote = "REMOTE"

// countryIndia is India's code.
const countryIndia = "IN"

// Place is what a job's location strings say about where the work is.
type Place struct {
	Countries       []string // ISO 3166-1 alpha-2 codes of every country the job names or implies (a US city implies US), sorted, unique
	Cities          []string // canonical city keys (lowercase, e.g. "bengaluru", "gurugram", "new-york") for recognised cities, sorted, unique
	Remote          bool     // the job can be done remotely (says remote / work from home / anywhere / distributed, or workMode REMOTE)
	RemoteCountries []string // when remote is limited to countries: their codes ("Remote - US" → [US]); empty when not limited by country
	RemoteRegions   []string // when remote is limited to regions: APAC, EMEA, EUROPE, AMERICAS, NORTH_AMERICA, LATAM, MIDDLE_EAST, ASIA
	RemoteAnywhere  bool     // explicitly worldwide: anywhere / worldwide / global / "Remote (Global)"

	regions         []string // every region named, remote or not
	elsewhere       bool     // names a place outside India that could not be pinned to a country ("CA" alone)
	remoteElsewhere bool     // remote is limited to a place outside India that could not be pinned to a country
}

// Answer is a yes / no / don't know.
type Answer int

const (
	// Unknown means the strings do not say.
	Unknown Answer = iota
	// Yes means they say yes.
	Yes
	// No means they say no.
	No
)

// String names the answer.
func (a Answer) String() string {
	switch a {
	case Yes:
		return "Yes"
	case No:
		return "No"
	default:
		return "Unknown"
	}
}

// Read reads a job's location strings (as crawled) and its work mode ("REMOTE", "HYBRID", "ONSITE" or "").
// Every string may hold several places ("A | B", "A; B"); the job's places are their union.
func Read(locations []string, workMode string) Place {
	var entries []*entry
	job := set{}
	for _, loc := range locations {
		for _, part := range splitEntries(loc) {
			e := scanEntry(part)
			entries = append(entries, e)
			job.addAll(e.context)
		}
	}
	for _, e := range entries {
		e.settle(job)
	}
	return assemble(entries, strings.EqualFold(strings.TrimSpace(workMode), workModeRemote))
}

// assemble joins the entries into a Place. When the job is remote, the entries that say remote and name a place limit
// where ("Remote - US | San Francisco" is remote in the US); when none of them names a place, every place the job names
// does ("Remote | New York | London" is remote in the US and the UK).
func assemble(entries []*entry, remoteMode bool) Place {
	countries, cities, regions := set{}, set{}, set{}
	p := Place{Remote: remoteMode}
	for _, e := range entries {
		countries.addAll(e.countries)
		cities.addAll(e.cities)
		regions.addAll(e.regions)
		p.Remote = p.Remote || e.remote || e.anywhere
		p.RemoteAnywhere = p.RemoteAnywhere || e.anywhere
		p.elsewhere = p.elsewhere || e.elsewhere
	}
	p.Countries, p.Cities, p.regions = countries.sorted(), cities.sorted(), regions.sorted()
	if p.Remote {
		p.limitRemote(entries)
	}
	return p
}

// limitRemote sets where a remote job is open.
func (p *Place) limitRemote(entries []*entry) {
	var limiting []*entry
	for _, e := range entries {
		if (e.remote || e.anywhere) && e.namesPlace() {
			limiting = append(limiting, e)
		}
	}
	if len(limiting) == 0 {
		limiting = entries
	}
	countries, regions := set{}, set{}
	for _, e := range limiting {
		countries.addAll(e.countries)
		regions.addAll(e.regions)
		p.remoteElsewhere = p.remoteElsewhere || e.elsewhere
	}
	p.RemoteCountries, p.RemoteRegions = countries.sorted(), regions.sorted()
}

// InIndia reports whether the job names India or an Indian city (onsite or hybrid there is possible).
func (p Place) InIndia() bool {
	return p.HasCountry(countryIndia)
}

// RemoteFromIndia answers whether someone living in India can take this remote job: Yes when it is open anywhere, in
// India, or in a region India is in (APAC, ASIA) — which covers a remote job whose only country is India; No when it is
// not remote or remote only elsewhere; Unknown when it is remote but names no place at all (plain "Remote").
func (p Place) RemoteFromIndia() Answer {
	switch {
	case !p.Remote:
		return No
	case p.RemoteAnywhere, slices.Contains(p.RemoteCountries, countryIndia), p.remoteInIndiasRegion():
		return Yes
	case len(p.RemoteCountries) > 0, len(p.RemoteRegions) > 0, p.remoteElsewhere:
		return No
	default:
		return Unknown
	}
}

// remoteInIndiasRegion reports whether remote is open in a region that includes India.
func (p Place) remoteInIndiasRegion() bool {
	return slices.ContainsFunc(p.RemoteRegions, func(r string) bool { return regionsWithIndia[r] })
}

// HasCountry reports whether the job names the country (ISO alpha-2 code, any case).
func (p Place) HasCountry(code string) bool {
	return slices.Contains(p.Countries, strings.ToUpper(code))
}

// HasCity reports whether the job names the city (a key such as "bengaluru").
func (p Place) HasCity(key string) bool {
	return slices.Contains(p.Cities, key)
}

// named reports whether the strings name any place, region or remote work at all.
func (p Place) named() bool {
	return len(p.Countries) > 0 || len(p.regions) > 0 || p.Remote || p.elsewhere
}

package place

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"
)

// c lists codes or keys; nil means none.
func c(v ...string) []string { return v }

// readCase is one location string (entries joined by " | ") and what it must read as.
type readCase struct {
	loc       string
	mode      string
	countries []string
	cities    []string // nil: not checked
	remote    bool
	rc        []string // RemoteCountries
	rr        []string // RemoteRegions
	anywhere  bool
	answer    Answer
}

// onsite is a case for a job that is not remote.
func onsite(loc string, countries, cities []string) readCase {
	return readCase{loc: loc, countries: countries, cities: cities, answer: No}
}

// remoteIn is a case for a remote job limited to countries.
func remoteIn(loc string, countries, rc []string, answer Answer) readCase {
	return readCase{loc: loc, countries: countries, remote: true, rc: rc, answer: answer}
}

func TestRead(t *testing.T) {
	cases := []readCase{
		// India, every way job boards write it
		onsite("Bengaluru, Karnataka, IND", c("IN"), c("bengaluru")),
		onsite("BENGALURU, KARNATAKA, India", c("IN"), c("bengaluru")),
		onsite("Bangalore, India", c("IN"), c("bengaluru")),
		onsite("Bangalore", c("IN"), c("bengaluru")),
		onsite("Bengaluru, KA, India", c("IN"), c("bengaluru")),
		onsite("IND - Bengaluru", c("IN"), c("bengaluru")),
		onsite("IN - Bangalore", c("IN"), c("bengaluru")),
		onsite("Bengaluru-VTP", c("IN"), c("bengaluru")),
		onsite("SpotDraft HQ, Bengaluru", c("IN"), c("bengaluru")),
		onsite("Office - India (Bangalore - Prestige Dynasty Phase 2)", c("IN"), c("bengaluru")),
		onsite("Hybrid in Bengaluru, India", c("IN"), c("bengaluru")),
		onsite("Hyderabad, Telangana, IND", c("IN"), c("hyderabad")),
		onsite("Hyderabad, Telangāna, India", c("IN"), c("hyderabad")),
		onsite("Secunderabad", c("IN"), c("hyderabad")),
		onsite("Gurgaon, Haryana, India", c("IN"), c("gurugram")),
		onsite("Gurugram, HR, India", c("IN"), c("gurugram")),
		onsite("Mumbai, Maharashtra, IND", c("IN"), c("mumbai")),
		onsite("Thane, MH, India", c("IN"), c("thane")),
		onsite("Navi Mumbai", c("IN"), c("navi-mumbai")),
		onsite("Noida, UP, India", c("IN"), c("noida")),
		onsite("Greater Noida", c("IN"), c("noida")),
		onsite("New Delhi, DL, India", c("IN"), c("delhi")),
		onsite("India, Delhi NCR", c("IN"), c("delhi")),
		onsite("Chennai, TN, India", c("IN"), c("chennai")),
		onsite("Kolkata, West Bengal, IND", c("IN"), c("kolkata")),
		onsite("Patna, BR, India", c("IN"), c("patna")),
		onsite("Bhubaneswar, OR, India", c("IN"), c("bhubaneswar")),
		onsite("Raipur, CT, India", c("IN"), c("raipur")),
		onsite("Office - Mohali, India", c("IN"), c("chandigarh")),
		onsite("Pune, MH, India", c("IN"), c("pune")),
		onsite("Ringus, Sikar, RJ, India", c("IN"), c("sikar")),
		onsite("NA, MH, India", c("IN"), c()),
		onsite("Telangana, IND", c("IN"), c()),
		onsite("India", c("IN"), c()),
		onsite("IN", c("IN"), c()),
		onsite("Cochin", c("IN"), c("kochi")),
		onsite("Bangalore, IND; Mohali, IND", c("IN"), c("bengaluru", "chandigarh")),

		// United States
		onsite("San Francisco, CA", c("US"), c("san-francisco")),
		onsite("New York, NY", c("US"), c("new-york")),
		onsite("Austin, TX", c("US"), c("austin")),
		onsite("Massachusetts - Boston", c("US"), c("boston")),
		onsite("US-CA-Menlo Park", c("US"), c("menlo-park")),
		onsite("US-CA-Dublin", c("US"), c()),
		onsite("Washington, D.C.", c("US"), c("washington-dc")),
		onsite("San Francisco Bay Area", c("US"), c("san-francisco")),
		onsite("sf", c("US"), c("san-francisco")),
		onsite("US-NYC", c("US"), c("new-york")),
		onsite("St. Louis, MO", c("US"), c("st-louis")),
		onsite("Indianapolis, IN", c("US"), c("indianapolis")),
		onsite("Atlanta, Georgia", c("US"), c("atlanta")),
		onsite("Raleigh, US, North Carolina", c("US"), c("raleigh")),
		onsite("Field Position - USA", c("US"), c()),
		onsite("Portland, OR", c("US"), c("portland")),
		onsite("Perth, WA", c("AU"), c("perth")),
		onsite("Salem, Oregon", c("US"), c()),

		// Canada, the UK, Europe, Asia Pacific and others
		onsite("Toronto, ON", c("CA"), c("toronto")),
		onsite("Vancouver, BC", c("CA"), c("vancouver")),
		onsite("Toronto, ON, CA", c("CA"), c("toronto")),
		onsite("Ontario, CA", c("CA"), c()),
		onsite("CA - Toronto", c("CA"), c("toronto")),
		onsite("Toronto, CAN", c("CA"), c("toronto")),
		onsite("London, UK", c("GB"), c("london")),
		onsite("London, England", c("GB"), c("london")),
		onsite("City of London Corporation, GBR", c("GB"), c("london")),
		onsite("GB-London", c("GB"), c("london")),
		onsite("Dublin, IE", c("IE"), c("dublin")),
		onsite("DE - Berlin", c("DE"), c("berlin")),
		onsite("Zürich, Switzerland", c("CH"), c("zurich")),
		onsite("Poland - Cracow", c("PL"), c("krakow")),
		onsite("NL-Amsterdam", c("NL"), c("amsterdam")),
		onsite("Brno, South Moravian, Czech Republic", c("CZ"), c("brno")),
		onsite("Tokyo, JPN", c("JP"), c("tokyo")),
		onsite("SG - Singapore", c("SG"), c()),
		onsite("Bangkok (One Bangkok Office)", c("TH"), c("bangkok")),
		onsite("HK - Hong Kong SAR", c("HK"), c()),
		onsite("Korea", c("KR"), c()),
		onsite("Taguig, Taguig, Philippines", c("PH"), c("taguig")),
		onsite("Tel Aviv-Yafo", c("IL"), c("tel-aviv")),
		onsite("Dubai, United Arab Emirates", c("AE"), c("dubai")),
		onsite("São Paulo", c("BR"), c("sao-paulo")),
		onsite("Croatia - Zagreb", c("HR"), c("zagreb")),
		onsite("US / Canada", c("CA", "US"), c()),
		onsite("Amsterdam, The Netherlands; Dublin, Ireland", c("IE", "NL"), c("amsterdam", "dublin")),

		// no place at all
		onsite("Hybrid", c(), c()),
		onsite("In-Office", c(), c()),
		onsite("Multiple Locations", c(), c()),
		onsite("", c(), c()),
		onsite("Sigmoid", c(), c()),

		// remote, limited to countries
		remoteIn("Remote - USA", c("US"), c("US"), No),
		remoteIn("Remote - US", c("US"), c("US"), No),
		remoteIn("US Remote", c("US"), c("US"), No),
		remoteIn("Remote, United States", c("US"), c("US"), No),
		remoteIn("United States - Remote", c("US"), c("US"), No),
		remoteIn("Remote (USA)", c("US"), c("US"), No),
		remoteIn("U.S. Remote", c("US"), c("US"), No),
		remoteIn("Remote in Canada", c("CA"), c("CA"), No),
		remoteIn("REMOTE IN CANADA", c("CA"), c("CA"), No),
		remoteIn("Remote - California", c("US"), c("US"), No),
		remoteIn("Remote - TX", c("US"), c("US"), No),
		remoteIn("Remote - US | Remote - CA", c("US"), c("US"), No),
		remoteIn("Remote - UK", c("GB"), c("GB"), No),
		remoteIn("Cardiff, London or Remote (UK)", c("GB"), c("GB"), No),
		remoteIn("Remote, Germany | Remote - Germany", c("DE"), c("DE"), No),
		remoteIn("Remote - India", c("IN"), c("IN"), Yes),
		remoteIn("Remote, India", c("IN"), c("IN"), Yes),
		remoteIn("India - Remote", c("IN"), c("IN"), Yes),
		remoteIn("Bengaluru (Remote)", c("IN"), c("IN"), Yes),
		remoteIn("Remote - Bangalore", c("IN"), c("IN"), Yes),
		remoteIn("Hybrid | Remote India", c("IN"), c("IN"), Yes),
		remoteIn("Pune or Bangalore, India | Remote", c("IN"), c("IN"), Yes),
		remoteIn("Remote | New York | London", c("GB", "US"), c("GB", "US"), No),
		remoteIn("Remote - US | San Francisco", c("US"), c("US"), No),
		remoteIn("Bengaluru, Karnataka, India; Gurugram, Haryana, India | United States - Remote", c("IN", "US"), c("US"), No),
		{
			loc: "United States | Canada | United Kingdom | Australia | The Netherlands | India", mode: "REMOTE",
			countries: c("AU", "CA", "GB", "IN", "NL", "US"), remote: true, rc: c("AU", "CA", "GB", "IN", "NL", "US"), answer: Yes,
		},
		remoteIn("PHL Remote | Philippines -Remote", c("PH"), c("PH"), No),
		{loc: "Bengaluru", mode: "REMOTE", countries: c("IN"), remote: true, rc: c("IN"), answer: Yes},
		{loc: "Singapore", mode: "remote", countries: c("SG"), remote: true, rc: c("SG"), answer: No},
		{loc: "Remote - CA", countries: c(), remote: true, answer: No},

		// remote, limited to regions, worldwide, or nowhere in particular
		{loc: "Remote — EMEA", remote: true, rr: c(RegionEMEA), answer: No},
		{loc: "Remote, Europe", remote: true, rr: c(RegionEurope), answer: No},
		{loc: "Remote - APAC", remote: true, rr: c(RegionAPAC), answer: Yes},
		{loc: "Remote, AMER", remote: true, rr: c(RegionAmericas), answer: No},
		{loc: "Remote North America", remote: true, rr: c(RegionNorthAmerica), answer: No},
		{loc: "Remote - Asia", remote: true, rr: c(RegionAsia), answer: Yes},
		{loc: "Remote, Germany, EMEA | DEU - Remote", countries: c("DE"), remote: true, rc: c("DE"), rr: c(RegionEMEA), answer: No},
		{loc: "Anywhere", remote: true, anywhere: true, answer: Yes},
		{loc: "Remote (Worldwide)", remote: true, anywhere: true, answer: Yes},
		{loc: "Remote (Global)", remote: true, anywhere: true, answer: Yes},
		{loc: "Distributed, Global", remote: true, anywhere: true, answer: Yes},
		{loc: "Remote", remote: true, answer: Unknown},
		{loc: "Work from home", remote: true, answer: Unknown},
		{loc: "Any Office or Remote", remote: true, answer: Unknown},
		{loc: "", mode: "REMOTE", remote: true, answer: Unknown},
		{loc: "Hybrid", mode: "HYBRID", answer: No},
	}
	if len(cases) < 90 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.loc, func(t *testing.T) {
			p := Read([]string{tc.loc}, tc.mode)
			check(t, "Countries", p.Countries, tc.countries)
			if tc.cities != nil {
				check(t, "Cities", p.Cities, tc.cities)
			}
			check(t, "RemoteCountries", p.RemoteCountries, tc.rc)
			check(t, "RemoteRegions", p.RemoteRegions, tc.rr)
			if p.Remote != tc.remote || p.RemoteAnywhere != tc.anywhere {
				t.Errorf("Remote=%v RemoteAnywhere=%v, want %v %v", p.Remote, p.RemoteAnywhere, tc.remote, tc.anywhere)
			}
			if got := p.RemoteFromIndia(); got != tc.answer {
				t.Errorf("RemoteFromIndia=%v, want %v", got, tc.answer)
			}
		})
	}
}

func check(t *testing.T, field string, got, want []string) {
	t.Helper()
	if len(got) != len(want) || !slices.Equal(got, want) {
		t.Errorf("%s=%v, want %v", field, got, want)
	}
}

func TestReadSeveralStrings(t *testing.T) {
	p := Read([]string{"Bangalore, India", "Remote - United States", "London"}, "")
	check(t, "Countries", p.Countries, c("GB", "IN", "US"))
	check(t, "Cities", p.Cities, c("bengaluru", "london"))
	check(t, "RemoteCountries", p.RemoteCountries, c("US"))
	if !p.InIndia() || !p.HasCountry("us") || !p.HasCity("london") || p.HasCity("mumbai") {
		t.Errorf("helpers disagree with %+v", p)
	}
	if p.RemoteFromIndia() != No {
		t.Errorf("RemoteFromIndia=%v, want No", p.RemoteFromIndia())
	}
	if Read(nil, "").InIndia() {
		t.Error("no strings named India")
	}
}

// readLines reads a testdata file, one entry per line.
func readLines(t *testing.T, name string) []string {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}

// unplaceable are common location strings that name no place at all.
var unplaceable = map[string]bool{"Hybrid": true, "In-Office": true, "N/A": true, "Sigmoid": true, "Multiple Locations": true}

func TestCoverageOfCommonLocations(t *testing.T) {
	const minCoverage = 0.97
	lines := readLines(t, "locations.txt")
	var missed []string
	allowed := 0
	for _, line := range lines {
		switch {
		case Read([]string{line}, "").named():
		case unplaceable[line]:
			allowed++
		default:
			missed = append(missed, line)
		}
	}
	coverage := 1 - float64(len(missed))/float64(len(lines))
	t.Logf("recognised %d of %d location strings, %d name no place (%.1f%% covered)",
		len(lines)-len(missed)-allowed, len(lines), allowed, coverage*100)
	if coverage < minCoverage {
		t.Errorf("coverage %.3f < %.2f; not recognised:\n%s", coverage, minCoverage, strings.Join(missed, "\n"))
	}
}

func TestRemoteJobs(t *testing.T) {
	foreign := []string{"US", "USA", "United States", "Canada", "UK", "United Kingdom", "Europe"}
	opening := []string{"India", "APAC", "Anywhere", "Global", "Worldwide", "Bangalore", "Bengaluru"}
	counts := map[Answer]int{}
	for _, line := range readLines(t, "remote.txt") {
		p := Read(strings.Split(line, " | "), "REMOTE")
		answer := p.RemoteFromIndia()
		counts[answer]++
		if answer == Yes && containsWord(line, foreign) && !containsWord(line, opening) {
			t.Errorf("%q: Yes, but it names only places outside India (%+v)", line, p)
		}
	}
	t.Logf("remote jobs open to India: Yes %d, No %d, Unknown %d", counts[Yes], counts[No], counts[Unknown])
	if counts[Unknown] > counts[Yes]+counts[No] {
		t.Errorf("too many unknowns: %v", counts)
	}
}

// containsWord reports whether s names any of the words (whole words, any case).
func containsWord(s string, words []string) bool {
	padded := " " + normalizeName(s) + " "
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(padded, " "+normalizeName(w)+" ") })
}

func TestIndiaCities(t *testing.T) {
	const minCities = 70
	cities := IndiaCities()
	if len(cities) < minCities {
		t.Fatalf("%d cities, want at least %d", len(cities), minCities)
	}
	if cities[0].Key != "bengaluru" {
		t.Errorf("first city %q, want the largest market first", cities[0].Key)
	}
	keys := map[string]bool{}
	for _, city := range cities {
		if keys[city.Key] {
			t.Errorf("key %q listed twice", city.Key)
		}
		keys[city.Key] = true
		if city.Name == "" || city.State == "" {
			t.Errorf("%q has no name or state", city.Key)
		}
		for _, name := range append([]string{city.Name}, city.Aliases...) {
			if got := CityKey(name); got != city.Key {
				t.Errorf("CityKey(%q)=%q, want %q", name, got, city.Key)
			}
			if p := Read([]string{name + ", India"}, ""); !p.HasCity(city.Key) || !p.InIndia() {
				t.Errorf("Read(%q) = %+v, want city %q in India", name, p, city.Key)
			}
		}
	}
	cities[0].Aliases[0] = "changed"
	if IndiaCities()[0].Aliases[0] == "changed" {
		t.Error("IndiaCities shares its slices with callers")
	}
}

func TestCityKey(t *testing.T) {
	cases := map[string]string{
		"Bangalore": "bengaluru", "  bengaluru ": "bengaluru", "BENGALURU": "bengaluru", "Gurgaon": "gurugram",
		"Delhi NCR": "delhi", "New Delhi": "delhi", "Secunderabad": "hyderabad", "Bombay": "mumbai", "Thane": "thane",
		"Navi Mumbai": "navi-mumbai", "Trivandrum": "thiruvananthapuram", "Vizag": "visakhapatnam", "NYC": "new-york",
		"São Paulo": "sao-paulo", "Sao Paulo": "sao-paulo", "Zurich": "zurich", "Atlantis": "", "": "", "India": "",
	}
	for name, want := range cases {
		if got := CityKey(name); got != want {
			t.Errorf("CityKey(%q)=%q, want %q", name, got, want)
		}
	}
}

func TestCountries(t *testing.T) {
	const minCountries = 190
	countries := Countries()
	if len(countries) < minCountries {
		t.Fatalf("%d countries, want at least %d", len(countries), minCountries)
	}
	if countries[0].Code != "IN" {
		t.Errorf("first country %v, want India", countries[0])
	}
	codes := map[string]bool{}
	for i, country := range countries {
		if codes[country.Code] {
			t.Errorf("%s listed twice", country.Code)
		}
		codes[country.Code] = true
		if i > 1 && normalizeName(countries[i-1].Name) > normalizeName(country.Name) {
			t.Errorf("%q listed before %q", countries[i-1].Name, country.Name)
		}
		if got := Read([]string{country.Name}, ""); !got.HasCountry(country.Code) && country.Code != "GE" {
			t.Errorf("Read(%q) = %v, want %s", country.Name, got.Countries, country.Code)
		}
	}
}

// TestNamesClaimedOnce keeps the data tables from naming one place two ways; the known clashes are settled by order.
func TestNamesClaimedOnce(t *testing.T) {
	known := []string{"georgia"} // the US state, not the country
	for _, name := range idx.duplicates {
		if !slices.Contains(known, name) {
			t.Errorf("%q is claimed by two entries", name)
		}
	}
}

func TestReadNeverPanics(t *testing.T) {
	inputs := []string{"", " ", "|||", ";;", "•", "-", "()", "Remote -", "IN IN IN", "ÄÖÜ", "日本", "🙂 Remote", strings.Repeat("New ", 50)}
	for _, s := range inputs {
		_ = Read([]string{s}, "REMOTE")
	}
}

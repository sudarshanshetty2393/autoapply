package place

import "testing"

func TestCleanWanted(t *testing.T) {
	cases := map[string]string{
		"INDIA": "INDIA", "india": "INDIA", "REMOTE_INDIA": "REMOTE_INDIA",
		"CITY:Bangalore": "CITY:bengaluru", "city:bengaluru": "CITY:bengaluru", "CITY:Gurgaon": "CITY:gurugram",
		"COUNTRY:sg": "COUNTRY:SG", "COUNTRY:IN": "COUNTRY:IN",
	}
	for in, want := range cases {
		if got, ok := CleanWanted(in); !ok || got != want {
			t.Errorf("CleanWanted(%q) = %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "CITY:", "CITY:Atlantis", "COUNTRY:XX", "INDIA:x", "Bengaluru", "MOON"} {
		if got, ok := CleanWanted(bad); ok {
			t.Errorf("CleanWanted(%q) = %q, want it refused", bad, got)
		}
	}
}

func TestFits(t *testing.T) {
	want := func(token string) Wanted {
		w, ok := ParseWanted(token)
		if !ok {
			t.Fatalf("bad token %q", token)
		}
		return w
	}
	cases := []struct {
		locations []string
		mode      string
		wanted    string
		fit       Answer
	}{
		{[]string{"Bengaluru, Karnataka, IND"}, "", "INDIA", Yes},
		{[]string{"Bengaluru, Karnataka, IND"}, "", "CITY:bengaluru", Yes},
		{[]string{"Bangalore, India"}, "HYBRID", "CITY:bengaluru", Yes},
		{[]string{"Hyderabad, Telangana, IND"}, "", "CITY:bengaluru", No},
		{[]string{"India"}, "", "CITY:bengaluru", Unknown},
		{[]string{"San Francisco, CA"}, "", "INDIA", No},
		{[]string{"San Francisco, CA"}, "", "COUNTRY:US", Yes},
		{[]string{"Singapore"}, "", "COUNTRY:SG", Yes},
		{[]string{"Remote - US"}, "REMOTE", "REMOTE_INDIA", No},
		{[]string{"United States - Remote"}, "REMOTE", "REMOTE_INDIA", No},
		{[]string{"Remote (Worldwide)"}, "REMOTE", "REMOTE_INDIA", Yes},
		{[]string{"Remote, India"}, "REMOTE", "REMOTE_INDIA", Yes},
		{[]string{"Remote - APAC"}, "REMOTE", "REMOTE_INDIA", Yes},
		{[]string{"Remote"}, "REMOTE", "REMOTE_INDIA", Unknown},
		{[]string{"Bengaluru, Karnataka, IND"}, "ONSITE", "REMOTE_INDIA", No},
		{[]string{"Hybrid"}, "HYBRID", "INDIA", Unknown},
	}
	for _, c := range cases {
		if got := Read(c.locations, c.mode).Fits(want(c.wanted)); got != c.fit {
			t.Errorf("%v (%s) fits %s = %v, want %v", c.locations, c.mode, c.wanted, got, c.fit)
		}
	}
}

func TestRemoteFromIndiaText(t *testing.T) {
	cases := map[string]Answer{
		"This role is remote. You must be based in the United States.":         No,
		"Candidates must be authorized to work in the US without sponsorship.": No,
		"Fully remote (US only), overlapping with Pacific Time.":               No,
		"We are a fully distributed team and hire anywhere in the world.":      Yes,
		"Remote, open to candidates in India and across APAC.":                 Yes,
		"Join our team building payments infrastructure in Go and PostgreSQL.": Unknown,
	}
	for jd, want := range cases {
		if got := RemoteFromIndiaText(jd); got != want {
			t.Errorf("RemoteFromIndiaText(%q) = %v, want %v", jd, got, want)
		}
	}
}

func TestSponsorshipText(t *testing.T) {
	cases := map[string]Sponsorship{
		"We are unable to provide visa sponsorship for this role.":                               SponsorNo,
		"Applicants must already have the right to work in the UK; we do not offer sponsorship.": SponsorNo,
		"Visa sponsorship is available for the right candidate, with a relocation package.":      SponsorYes,
		"We can sponsor a work visa and help you relocate to Berlin.":                            SponsorYes,
		"Build backend services in Go.":                                                          SponsorUnknown,
	}
	for jd, want := range cases {
		if got := SponsorshipText(jd); got != want {
			t.Errorf("SponsorshipText(%q) = %v, want %v", jd, got, want)
		}
	}
}

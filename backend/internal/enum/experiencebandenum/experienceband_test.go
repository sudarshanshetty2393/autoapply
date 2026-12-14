package experiencebandenum

import (
	"slices"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
)

func TestFresherNeverSeesSeniorTitles(t *testing.T) {
	levels := FRESHER.Levels(false)
	for _, l := range []jobtitle.Level{jobtitle.SENIOR, jobtitle.STAFF, jobtitle.MANAGER, jobtitle.INTERN, jobtitle.MID} {
		if slices.Contains(levels, l) {
			t.Errorf("a fresher sees %s titles", l)
		}
	}
	if !slices.Contains(FRESHER.Levels(true), jobtitle.INTERN) {
		t.Error("a fresher who wants internships doesn't see them")
	}
	for _, b := range Ordered {
		if !slices.Contains(b.Levels(false), jobtitle.UNKNOWN) {
			t.Errorf("%s drops titles with no level word", b)
		}
	}
}

func TestBandsCoverEveryYear(t *testing.T) {
	cases := map[float64]ExperienceBand{0: FRESHER, 0.5: FRESHER, 1: JUNIOR, 2.9: JUNIOR, 3: MID, 5: MID, 6: SENIOR, 15: SENIOR}
	for years, want := range cases {
		if got := ForYears(years); got != want {
			t.Errorf("ForYears(%v) = %s, want %s", years, got, want)
		}
	}
	prevMax := -1
	for _, b := range Ordered {
		lo, hi := b.Years()
		if lo > hi || lo > prevMax+1 {
			t.Errorf("%s years %d-%d leave a gap after %d", b, lo, hi, prevMax)
		}
		prevMax = hi
	}
}

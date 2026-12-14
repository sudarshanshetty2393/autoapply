package skills

import (
	"slices"
	"testing"
)

func TestImpliedNamesAreInTheDictionary(t *testing.T) {
	d := Default()
	for from, tos := range implies {
		for _, s := range append([]string{from}, tos...) {
			if d.Normalize(s) != s || d.CategoryOf(s) == "" {
				t.Errorf("%q (implied by %q) is not a dictionary name", s, from)
			}
		}
	}
}

func TestImpliedFollowsChains(t *testing.T) {
	got := Implied("Next.js")
	for _, want := range []string{"React", "JavaScript"} {
		if !slices.Contains(got, want) {
			t.Errorf("Next.js implies %v, missing %s", got, want)
		}
	}
	if slices.Contains(Implied("Java"), "Spring Boot") {
		t.Error("Java must not imply Spring Boot")
	}
	if got := WithImplied([]string{"Spring Boot", "Java"}); !slices.Equal(got, []string{"Spring Boot", "Java", "Spring"}) {
		t.Errorf("WithImplied = %v", got)
	}
}

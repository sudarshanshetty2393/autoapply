package jobcategoryenum

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// The web app's category picker (web/src/features/search/options.ts) must offer exactly the categories the server
// accepts, in the same order.
func TestWebPickerOffersExactlyTheSelectableCategories(t *testing.T) {
	src, err := os.ReadFile("../../../../web/src/features/search/options.ts")
	if err != nil {
		t.Skipf("web app not checked out next to the backend: %v", err)
	}

	block := regexp.MustCompile(`(?s)export const JOB_CATEGORIES = \[(.*?)\] as const`).FindSubmatch(src)
	if block == nil {
		t.Fatal("JOB_CATEGORIES not found in options.ts")
	}

	var web []string
	for _, m := range regexp.MustCompile(`value: '([A-Z_]+)'`).FindAllSubmatch(block[1], -1) {
		web = append(web, string(m[1]))
	}

	server := make([]string, 0, len(Selectable))
	for _, c := range Selectable {
		server = append(server, string(c))
	}

	if !slices.Equal(web, server) {
		t.Errorf("web picker categories\n%v\nserver Selectable\n%v", web, server)
	}
}

func TestRelatedPairsAreSelectableAndSymmetric(t *testing.T) {
	for _, p := range Related {
		for _, c := range p {
			if !slices.Contains(Selectable, c) {
				t.Errorf("related category %s is not selectable", c)
			}
		}
		if !AreRelated(string(p[0]), string(p[1])) || !AreRelated(string(p[1]), string(p[0])) {
			t.Errorf("%s and %s should be related both ways", p[0], p[1])
		}
	}

	if AreRelated(string(BACKEND), string(CIVIL)) || AreRelated(string(BACKEND), string(BACKEND)) {
		t.Error("unrelated categories reported as related")
	}

	if len(JobCategoryEnumMap) != len(Selectable)+1 || JobCategoryEnumMap["OTHER"] != OTHER {
		t.Errorf("enum map has %d entries, want every selectable category plus OTHER", len(JobCategoryEnumMap))
	}
}

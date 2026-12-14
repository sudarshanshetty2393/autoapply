package jobtitle

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
)

func TestLevelOf(t *testing.T) {
	cases := map[string]Level{
		// juniors
		"Software Development Engineer I":               JUNIOR,
		"Software Dev Engineer I, Amazon University":    JUNIOR,
		"SDE-1 (Backend)":                               JUNIOR,
		"Associate Software Engineer":                   JUNIOR,
		"Graduate Engineer Trainee":                     JUNIOR,
		"Junior Data Analyst":                           JUNIOR,
		"Jr. Developer":                                 JUNIOR,
		"New Grad Software Engineer 2026":               JUNIOR,
		"Associate Consultant":                          JUNIOR,
		"Associate Product Manager":                     JUNIOR,
		"Associate Engineer II":                         MID,
		"Software Engineer II":                          MID,
		"SDE II, Global Trade Foundations":              MID,
		"Credit & Collections Analyst 2-Fin":            MID,
		"Intermediate Backend Engineer":                 MID,
		"Assistant Manager - Finance":                   MID,
		"Associate Manager":                             MID,
		"Senior Software Engineer":                      SENIOR,
		"Sr. Software Engineer":                         SENIOR,
		"Software Engineer III":                         SENIOR,
		"SDE 3":                                         SENIOR,
		"Senior Associate - Deal Desk":                  SENIOR,
		"Senior Product Manager":                        SENIOR,
		"Staff Software Engineer - Backend":             STAFF,
		"Principal Engineer":                            STAFF,
		"Lead Solutions Architect":                      STAFF,
		"Solutions Architect":                           STAFF,
		"Team Lead - AMZL":                              STAFF,
		"Engineering Manager, Workload Resilience":      MANAGER,
		"Manager I, Engineering - Language Platform":    MANAGER,
		"Senior Manager, Strategic Sourcing":            MANAGER,
		"Director - Integrated and Field Marketing":     MANAGER,
		"Head of Engineering":                           MANAGER,
		"VP, Sales":                                     MANAGER,
		"Field CTO":                                     MANAGER,
		"Talent Acquisition Intern":                     INTERN,
		"Software Engineering Internship (Summer 2027)": INTERN,
		"Co-op, Data Science":                           INTERN,
		// "Manager" that names the job: no level of its own
		"Product Manager, API Platform":              UNKNOWN,
		"Social Media Manager":                       UNKNOWN,
		"Strategic Account Manager":                  UNKNOWN,
		"Program Manager, Technology Capital Builds": UNKNOWN,
		"Software Engineer":                          UNKNOWN,
		"Member of Technical Staff":                  UNKNOWN,
		"Member of Technical Staff III":              SENIOR,
		"Data Scientist":                             UNKNOWN,
		"Lead Generation Specialist":                 UNKNOWN,
		"L2 Support Engineer":                        UNKNOWN,
		"Enterprise Account Executive":               UNKNOWN,
	}
	for title, want := range cases {
		if got := LevelOf(title); got != want {
			t.Errorf("LevelOf(%q) = %s, want %s", title, got, want)
		}
	}
}

func TestReadKinds(t *testing.T) {
	cases := []struct {
		title    string
		kinds    []jobcategoryenum.JobCategory
		software bool
	}{
		{"Senior Software Engineer, Backend (Workload Safety)", []jobcategoryenum.JobCategory{jobcategoryenum.BACKEND}, true},
		{"Senior Software Engineer (Typescript / Front-end) - AI/ML", []jobcategoryenum.JobCategory{jobcategoryenum.FRONTEND, jobcategoryenum.ML}, true},
		{"SDE II, Global Trade Foundations", nil, true},
		{"Software Engineer, Insurance", nil, true},
		{"Java Software Engineer", nil, true},
		{"Full Stack Developer", []jobcategoryenum.JobCategory{jobcategoryenum.FULL_STACK}, false},
		{"Android Developer", []jobcategoryenum.JobCategory{jobcategoryenum.MOBILE}, false},
		{"Site Reliability Engineer", []jobcategoryenum.JobCategory{jobcategoryenum.DEVOPS}, false},
		{"Data Scientist", []jobcategoryenum.JobCategory{jobcategoryenum.ML}, false},
		{"Enterprise Account Executive", []jobcategoryenum.JobCategory{jobcategoryenum.SALES}, false},
		{"Senior Financial Analyst", []jobcategoryenum.JobCategory{jobcategoryenum.FINANCE, jobcategoryenum.ANALYTICS}, false},
		{"Recruiting Coordinator", []jobcategoryenum.JobCategory{jobcategoryenum.HR}, false},
		{"Assistant Manager_HRBP", []jobcategoryenum.JobCategory{jobcategoryenum.HR}, false},
		{"Talent Discovery Sourcer", []jobcategoryenum.JobCategory{jobcategoryenum.HR}, false},
		{"Deputy Manager - PMO", []jobcategoryenum.JobCategory{jobcategoryenum.OPERATIONS}, false},
	}
	for _, c := range cases {
		got := Read(c.title)
		for _, k := range c.kinds {
			if !slices.Contains(got.Kinds, k) {
				t.Errorf("Read(%q).Kinds = %v, want it to include %s", c.title, got.Kinds, k)
			}
		}
		if c.kinds == nil && len(got.Kinds) > 0 && c.software {
			t.Errorf("Read(%q).Kinds = %v, want none (a generic software title)", c.title, got.Kinds)
		}
		if got.Software != c.software {
			t.Errorf("Read(%q).Software = %v, want %v", c.title, got.Software, c.software)
		}
	}
}

func TestMatchesUsesSynonyms(t *testing.T) {
	yes := [][2]string{
		{"SDE II - Payments", "Software Engineer"},
		{"Software Development Engineer, RBS Tech", "SDE"},
		{"Back-End Developer", "Backend Engineer"},
		{"Sr. Full-Stack Engineer", "Full Stack Developer"},
		{"Member of Technical Staff", "Software Engineer"},
		{"iOS Engineer", "Mobile Developer"},
	}
	for _, c := range yes {
		if !Matches(c[0], c[1]) {
			t.Errorf("Matches(%q, %q) = false", c[0], c[1])
		}
	}
	no := [][2]string{
		{"GUI Engineer", "UI Engineer"},
		{"Backend Engineer", "Software Engineer"},
		{"Data Engineer", "Data Scientist"},
		{"Anything", ""},
	}
	for _, c := range no {
		if Matches(c[0], c[1]) {
			t.Errorf("Matches(%q, %q) = true", c[0], c[1])
		}
	}
	if HasWord("Aqua Engineer", "QA") || !HasWord("QA Engineer", "qa") {
		t.Error("HasWord must match whole words only")
	}
}

// TestRealTitles reads the 1,500 most common titles from the live data: most must name a kind of work (or be a
// generic software title), and senior titles must never read as junior.
func TestRealTitles(t *testing.T) {
	f, err := os.Open("testdata/titles.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	total, placed := 0, 0
	var unplaced []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		title := sc.Text()
		total++
		r := Read(title)
		if len(r.Kinds) > 0 || r.Software {
			placed++
		} else if len(unplaced) < 40 {
			unplaced = append(unplaced, title)
		}

		lower := strings.ToLower(title)
		if (strings.Contains(lower, "senior") || strings.Contains(lower, "principal") || strings.Contains(lower, "director")) &&
			(r.Level == JUNIOR || r.Level == INTERN || r.Level == UNKNOWN) {
			t.Errorf("%q read as %s", title, r.Level)
		}
	}

	share := float64(placed) / float64(total)
	// the rest go to the AI reader, which judges the kind of work by the job's duties
	t.Logf("%d of %d titles name a kind of work (%.1f%%)", placed, total, share*100)
	if share < 0.8 {
		t.Errorf("only %.1f%% of real titles name a kind of work; some unplaced: %s", share*100, strings.Join(unplaced, "; "))
	}
}

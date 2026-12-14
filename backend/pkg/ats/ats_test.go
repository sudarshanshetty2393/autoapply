package ats

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// read extracts a synthetic test resume (pdftext/testdata) the way the app does: text and layout.
func read(t *testing.T, name string) Input {
	t.Helper()
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("poppler is not installed")
	}
	pdf, err := os.ReadFile("../pdftext/testdata/" + name + ".pdf")
	if err != nil {
		t.Fatal(err)
	}
	ex := pdftext.Extractor{BinPath: bin, Timeout: 20 * time.Second}
	text, _ := ex.Extract(context.Background(), pdf)
	layout, err := ex.Layout(context.Background(), pdf)
	if err != nil {
		t.Fatal(err)
	}
	return Input{
		Layout: layout, Text: text, Doc: doc(), FileName: "Arjun-Mehta-Backend.pdf", Demand: demand(), Basis: 40,
		ResumeSkills: []string{"Java", "Spring Boot", "Go", "PostgreSQL", "Kafka"},
	}
}

// doc is the AI reading of the synthetic resume (what StructureResume returns for it)
func doc() *resumedoc.Doc {
	return &resumedoc.Doc{
		Summary: "Backend developer with 1.5 years building payment APIs in Java and Go.",
		Skills:  []string{"Java", "Spring Boot", "Go", "PostgreSQL", "Kafka", "React", "Node.js", "Git", "Docker"},
		Experience: []resumedoc.Role{
			{Title: "Backend Developer", Company: "Acme Payments", Start: "Jun 2024", End: "Present", Bullets: []string{
				"Built payment APIs in Java and Spring Boot handling 20,000 requests a day",
				"Cut report generation time by 40% by moving batch jobs to Kafka consumers",
				"Worked on the PostgreSQL schema for refunds",
			}},
			{Title: "Software Engineering Intern", Company: "Brightlane Labs", Start: "Jan 2024", End: "May 2024", Bullets: []string{
				"Wrote REST endpoints in Go for the onboarding service", "Added unit tests that raised coverage from 52% to 78%",
			}},
		},
		Education: []resumedoc.School{{Degree: "B.Tech, Computer Science", Institution: "Pune Institute of Technology", Start: "2020", End: "2024"}},
		Headings:  []string{"Summary", "Experience", "Projects", "Education", "Skills"},
	}
}

func demand() []Keyword {
	return []Keyword{{Skill: "Java", Share: 0.6}, {Skill: "Docker", Share: 0.41}, {Skill: "Kubernetes", Share: 0.22}, {Skill: "AWS", Share: 0.2}}
}

func has(r Report, level Level, title string) bool {
	for _, f := range r.Findings {
		if f.Level == level && strings.Contains(f.Title, title) {
			return true
		}
	}
	return false
}

func TestCleanResumeScoresHigh(t *testing.T) {
	r := Check(read(t, "good"))
	if r.Score < 80 {
		t.Errorf("a clean resume scored %d: %+v", r.Score, r.Findings)
	}
	for _, f := range r.Findings {
		if f.Level == FIX {
			t.Errorf("unexpected fix on a clean resume: %+v", f)
		}
	}
	if !has(r, IMPROVE, "doesn't show") {
		t.Error("missing keywords (Kubernetes, AWS) not reported")
	}
}

func TestEachProblemIsFoundAndCosts(t *testing.T) {
	good := Check(read(t, "good")).Score
	cases := []struct {
		name  string
		level Level
		title string
	}{
		{"two-column", FIX, "Two-column"},
		{"header-contact", FIX, "header or footer"},
		{"icons-photo", IMPROVE, "Icons"},
		{"scanned", FIX, "can't read"},
	}
	for _, c := range cases {
		r := Check(read(t, c.name))
		if !has(r, c.level, c.title) {
			t.Errorf("%s: no %s finding %q in %+v", c.name, c.level, c.title, r.Findings)
		}
		if r.Score >= good {
			t.Errorf("%s scored %d, not below the clean resume's %d", c.name, r.Score, good)
		}
	}
}

func TestLongResumeForAFresher(t *testing.T) {
	in := read(t, "long")
	years := 1.0
	in.ExperienceYears = &years
	if r := Check(in); !has(r, IMPROVE, "pages is long") {
		t.Errorf("a 2-page fresher resume not flagged: %+v", r.Findings)
	}
}

func TestContentChecks(t *testing.T) {
	in := Input{
		Text:   "Experience\n" + strings.Repeat("word ", 60) + "\nEducation\nSkills\na@b.co +91 98765 43210 linkedin.com/in/x",
		Layout: pdftext.Layout{Pages: 1}, Doc: &resumedoc.Doc{
			Summary: "I am a passionate developer.",
			Experience: []resumedoc.Role{{Title: "Developer", Company: "X", Start: "06/2023", End: "Mar 2024", Bullets: []string{
				"Responsible for the backend", "Worked on many things", "Helped the team with tasks",
			}}},
			Headings: []string{"My Journey"},
		},
		Typos: []Typo{{Wrong: "devloper", Right: "developer"}},
	}
	r := Check(in)
	for _, want := range []string{"don't start with what you did", "show no result", "first person", "Spelling", "Unusual section", "different styles"} {
		found := false
		for _, f := range r.Findings {
			if strings.Contains(f.Title, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing finding %q in %+v", want, r.Findings)
		}
	}
	// keywords weren't checked (no matches yet): the score is scaled over the areas that were
	for _, a := range r.Areas {
		if a.Key == Keywords && a.Checked {
			t.Error("keywords marked checked with no demand data")
		}
	}
}

func TestReportOrdersFixesFirst(t *testing.T) {
	r := Check(read(t, "two-column"))
	if len(r.Findings) == 0 || r.Findings[0].Level != FIX {
		t.Errorf("first finding is %+v", r.Findings)
	}
}

func TestNoFalseAlarms(t *testing.T) {
	in := read(t, "good")
	in.Doc.Experience[0].Bullets = append(in.Doc.Experience[0].Bullets, "Reduced disk I/O by 40% with batched writes")
	in.Text += "\nB.Tech, 2019 - 2023"
	r := Check(in)
	if has(r, IMPROVE, "first person") {
		t.Error("“I/O” read as first person")
	}

	// a resume whose only number-like run is a year range has no phone
	noPhone := Input{Text: "Experience\n" + strings.Repeat("word ", 60) + "\nEducation 2019 - 2023\nSkills\na@b.co", Layout: pdftext.Layout{Pages: 1}}
	if !has(Check(noPhone), FIX, "No phone") {
		t.Error("a year range counted as a phone number")
	}
}

func TestKeywordCopySaysWhereTheyComeFrom(t *testing.T) {
	in := read(t, "good")
	in.Source = SourceSearch
	for _, f := range Check(in).Findings {
		if f.Area == Keywords && f.Level == IMPROVE && !strings.Contains(strings.Join(f.Examples, " "), "jobs like the ones you search for") {
			t.Errorf("search-based keywords worded as matches: %v", f.Examples)
		}
	}
	in.Demand = nil
	if r := Check(in); r.Source != "" || r.Basis != 0 {
		t.Errorf("no keywords but source %q basis %d", r.Source, r.Basis)
	}
}

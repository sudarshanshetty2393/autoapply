// Package ats checks how well a resume will survive an applicant tracking system (ATS) and a recruiter's first look,
// and says exactly what to fix. It is pure Go: the layout comes from pdftext, the sections from the AI reading
// (resumedoc), the keywords from the user's real matches; the same input always gives the same report.
package ats

import (
	"math"
	"slices"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// Level says how much a finding matters.
type Level string

const (
	FIX     Level = "FIX"     // likely to lose the resume in an ATS or with a recruiter
	IMPROVE Level = "IMPROVE" // worth doing for a better result
	GOOD    Level = "GOOD"    // what already works
)

// Area keys, in the order they are shown.
const (
	Readable  = "READABLE"
	Structure = "STRUCTURE"
	Content   = "CONTENT"
	Keywords  = "KEYWORDS"
	Basics    = "BASICS"
)

// Finding is one thing the check noticed, said in plain words with how to fix it.
type Finding struct {
	Area     string   `json:"area"`
	Level    Level    `json:"level"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
	Examples []string `json:"examples,omitempty"`
}

// AreaScore is one of the five parts of the score.
type AreaScore struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Score int    `json:"score"`
	Max   int    `json:"max"`
	// Checked is false when the area couldn't be checked (no matches yet for keywords, no AI reading for content)
	Checked bool `json:"checked"`
}

// Where the keywords come from.
const (
	SourceMatches = "MATCHES" // the jobs matched to the user
	SourceSearch  = "SEARCH"  // recent open jobs of the kinds of work the user searches for (too few matches yet)
	SourceJob     = "JOB"     // one job description the user pasted
)

// Keyword is a skill the user's jobs ask for, with how often, and whether the resume shows it.
type Keyword struct {
	Skill string  `json:"skill"`
	Share float64 `json:"share"`
	Have  bool    `json:"have"`
}

// Report is the result of one check.
type Report struct {
	Score    int            `json:"score"`
	Areas    []AreaScore    `json:"areas"`
	Findings []Finding      `json:"findings"`
	Keywords []Keyword      `json:"keywords"`
	Layout   pdftext.Layout `json:"layout"`
	// Basis is how many jobs the keywords come from, and Source which jobs (a Source constant)
	Basis int `json:"basis"`
	// MaxScore and Verdict are set on the report shown to the user (Shown); Score is then the shown score
	MaxScore  int       `json:"maxScore,omitempty"`
	Verdict   string    `json:"verdict,omitempty"`
	Source    string    `json:"source,omitempty"`
	CheckedAt time.Time `json:"checkedAt"`
}

// Input is everything the check looks at.
type Input struct {
	Layout pdftext.Layout
	// Text is the resume's extracted text (contact details included: they are checked, never sent anywhere)
	Text string
	// Doc is the AI's reading into sections; nil when it isn't available (structure is then read from Text)
	Doc   *resumedoc.Doc
	Typos []Typo
	// FileName is the uploaded file's name
	FileName string
	// ExperienceYears is full-time experience read from the resume (nil: unknown)
	ExperienceYears *float64
	// Demand is how often each skill is asked for by the user's jobs (share 0-1), most asked first; Basis and
	// Source say which jobs
	Demand []Keyword
	Basis  int
	Source string
	// ResumeSkills are the skills matching uses for this resume
	ResumeSkills []string
	// Now is when the check runs
	Now time.Time
}

// Typo is a misspelt word and its correction.
type Typo struct {
	Wrong string `json:"wrong"`
	Right string `json:"right"`
}

// The most each area adds to the score; they sum to 100.
const (
	readableMax  = 30
	structureMax = 20
	contentMax   = 25
	keywordsMax  = 20
	basicsMax    = 5
	percent      = 100
)

var areaInfo = []struct {
	key, label string
	max        int
}{
	{Readable, "Readable by software", readableMax},
	{Structure, "Structure", structureMax},
	{Content, "Content", contentMax},
	{Keywords, "Keywords for your search", keywordsMax},
	{Basics, "Basics", basicsMax},
}

// Check runs every check and scores the resume out of 100. Areas that couldn't be checked don't count against it:
// the score is scaled over the areas that were.
func Check(in Input) Report {
	r := Report{Layout: in.Layout, Basis: in.Basis, Source: in.Source, CheckedAt: in.Now, Findings: []Finding{}, Keywords: []Keyword{}}
	c := &checker{in: in, scores: map[string]int{}, checked: map[string]bool{}}

	c.readable()
	c.structure()
	c.content()
	r.Keywords = c.keywords()
	c.basics()

	got, possible := 0, 0
	for _, a := range areaInfo {
		score := max(0, min(a.max, a.max+c.scores[a.key]))
		r.Areas = append(r.Areas, AreaScore{Key: a.key, Label: a.label, Score: score, Max: a.max, Checked: c.checked[a.key]})
		if c.checked[a.key] {
			got += score
			possible += a.max
		}
	}
	if possible > 0 {
		r.Score = int(math.Round(float64(got) * percent / float64(possible)))
	}
	if len(r.Keywords) == 0 {
		r.Basis, r.Source = 0, ""
	}

	// most important first: fixes, then improvements, then what's good
	order := map[Level]int{FIX: 0, IMPROVE: 1, GOOD: 2} //nolint:mnd // display order
	slices.SortStableFunc(c.findings, func(a, b Finding) int { return order[a.Level] - order[b.Level] })
	r.Findings = append(r.Findings, c.findings...)

	return r
}

type checker struct {
	in       Input
	scores   map[string]int // deductions per area (negative)
	checked  map[string]bool
	findings []Finding
}

func (c *checker) add(area string, level Level, deduct int, title, detail string, examples ...string) {
	c.scores[area] -= deduct
	c.findings = append(c.findings, Finding{Area: area, Level: level, Title: title, Detail: detail, Examples: examples})
}

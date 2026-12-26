package resumetex

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// what a resume says must come back exactly: nothing dropped, nothing moved under another heading
func TestAwkwardTextSurvives(t *testing.T) {
	lines := []string{"[2024] Won hackathon", "Ran tool --verbose ---x and ----y", "C# & .NET at 50% {x} ~ ^ \\ $5", "a – b — c", "[a] [b]"}
	d := resumedoc.Doc{
		Skills:     []string{".NET", "ASP.NET Core", "Node.js", "C++"},
		Experience: []resumedoc.Role{{Title: "Engineer", Company: "Acme", Bullets: lines}},
		Projects:   []resumedoc.Project{{Name: "Tool", Tech: []string{".NET Core", "Go"}, Bullets: []string{"Did it"}}},
		Education:  []resumedoc.School{{Degree: "B.Tech", Institution: "NIT", Grade: "8.2"}},
		Extra: []resumedoc.Extra{
			{Title: "Volunteer experience", Text: []string{}, Items: []string{"Taught kids at an NGO"}},
			{Title: "Open source projects", Text: []string{"[x] things"}, Items: []string{}},
			{Title: "Academic awards", Text: []string{"Dean's list"}, Items: []string{}},
			{Title: "Hobbies", Text: []string{}, Items: []string{"Chess"}},
		},
	}
	r := Parse(Write(resumedoc.Contact{Name: "A B"}, d))
	if len(r.Problems) != 0 {
		t.Errorf("problems = %+v", r.Problems)
	}
	if !reflect.DeepEqual(r.Doc.Experience[0].Bullets, lines) {
		t.Errorf("bullets = %q", r.Doc.Experience[0].Bullets)
	}
	if !reflect.DeepEqual(r.Doc.Skills, d.Skills) || !reflect.DeepEqual(r.Doc.Projects[0].Tech, d.Projects[0].Tech) {
		t.Errorf("skills = %q tech = %q", r.Doc.Skills, r.Doc.Projects[0].Tech)
	}
	if !reflect.DeepEqual(r.Doc.Extra, d.Extra) || r.Doc.Education[0].Grade != "8.2" {
		t.Errorf("extra = %+v education = %+v", r.Doc.Extra, r.Doc.Education)
	}
}

func TestASecondHeadingOfAKind(t *testing.T) {
	// only bullets: a section of its own, never under the last job
	r := Parse("\\section{Experience}\n\\role{Dev}{Acme}{}{}{}\n\\section{Volunteer experience}\n\\begin{itemize}\\item Taught kids\\end{itemize}")
	if len(r.Doc.Experience[0].Bullets) != 0 || len(r.Doc.Extra) != 1 || r.Doc.Extra[0].Title != "Volunteer experience" {
		t.Errorf("doc = %+v", r.Doc)
	}
	// with entries they share the section, and the user is told
	r = Parse("\\section{Projects}\n\\project{A}{}{}\n\\section{Open source projects}\n\\project{B}{}{}")
	if len(r.Doc.Projects) != 2 || len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Message, "Open source projects") || r.Problems[0].Line != 3 {
		t.Errorf("projects = %+v problems = %+v", r.Doc.Projects, r.Problems)
	}
}

// reading time must grow with the length, not its square; measured as a ratio, so a slow machine doesn't matter
func TestBrokenNestingStaysCheap(t *testing.T) {
	const small, times = 8 << 10, 8
	fastest := func(part string, size int) time.Duration {
		source, best := strings.Repeat(part, size/len(part)), time.Hour
		for range 3 {
			start := time.Now()
			Parse(source)
			best = min(best, time.Since(start))
		}
		return best
	}
	for _, part := range []string{`\x{`, `\textbf{`, `\\[`, `\item[`, `\'{`, `\href{a}{`} {
		// 8 times the length: about 8 times as long when linear, 64 when quadratic
		if ratio := float64(fastest(part, small*times)) / float64(fastest(part, small)); ratio > 3*times {
			t.Errorf("%q: %d times the length took %.0f times as long", part, times, ratio)
		} else {
			t.Logf("%q: %.1f", part, ratio)
		}
	}
}

func TestOneExtraSectionHasOneKey(t *testing.T) {
	d := resumedoc.Doc{Extra: []resumedoc.Extra{{Title: "Hobbies", Items: []string{"Chess"}}}, Sections: []string{"extra:0", "extra:00", "extra:+0", "extra:-0"}}
	if n := strings.Count(Write(resumedoc.Contact{}, d), "Chess"); n != 1 {
		t.Errorf("written %d times", n)
	}
}

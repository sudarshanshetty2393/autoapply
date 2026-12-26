package resumetex

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

func sample() (resumedoc.Contact, resumedoc.Doc) {
	c := resumedoc.Contact{Name: "Arjun Mehta", Email: "arjun_m@example.com", Phone: "+91 98765 43210", Location: "Bengaluru", Links: []string{"github.com/arjun_m"}}
	d := resumedoc.Doc{
		Summary: "Backend engineer: **Go** & Kafka, 100% remote ~ {happy} #1 at $5 \\ day.",
		Skills:  []string{"Go", "C#", "PostgreSQL"},
		SkillGroups: []resumedoc.SkillGroup{
			{Label: "Languages", Skills: []string{"Go", "C#"}}, {Label: "Data & infra", Skills: []string{"PostgreSQL"}},
		},
		Experience: []resumedoc.Role{
			{Title: "SDE-1", Company: "Acme & Sons", Location: "Pune", Start: "Jun 2023", End: "Present", Bullets: []string{"Cut p99 latency **40%** – from 200ms", "Owns the C++ client"}},
			{Title: "Intern", Company: "Beta", Bullets: []string{}},
		},
		Projects:       []resumedoc.Project{{Name: "Ledger", Tech: []string{"Go", "React"}, Date: "2024", Bullets: []string{"Used by 300+ people"}}},
		Education:      []resumedoc.School{{Degree: "B.Tech, CSE", Institution: "NIT Trichy", Start: "2019", End: "2023", Grade: "CGPA 8.4/10"}},
		Certifications: []string{"AWS SAA"}, Achievements: []string{"Rank 12 — ICPC"}, Headings: []string{},
		Titles: map[string]string{"experience": "Work Experience"},
		Extra:  []resumedoc.Extra{{Title: "Publications", Text: []string{"Two papers."}, Items: []string{"On queues"}}},
	}
	d.Sections = []string{"summary", "skills", "experience", "projects", "extra:0", "education", "certifications", "achievements"}
	return c, d
}

func TestWhatIsWrittenReadsBackTheSame(t *testing.T) {
	c, d := sample()
	got := Parse(Write(c, d))
	if len(got.Problems) != 0 {
		t.Errorf("problems: %+v", got.Problems)
	}
	if !reflect.DeepEqual(got.Contact, c) {
		t.Errorf("contact\n got %+v\nwant %+v", got.Contact, c)
	}
	if !reflect.DeepEqual(got.Doc, d) {
		t.Errorf("doc\n got %+v\nwant %+v", got.Doc, d)
	}
	if again := Write(got.Contact, got.Doc); again != Write(c, d) {
		t.Error("a second round trip changed the source")
	}
}

// the resume template most Overleaf users start from
const overleaf = `\documentclass[letterpaper,11pt]{article}
\usepackage[empty]{fullpage}
\newcommand{\resumeItem}[1]{\item\small{{#1 \vspace{-2pt}}}}
\begin{document}
\begin{center}
    \textbf{\Huge \scshape Jake Ryan} \\ \vspace{1pt}
    \small 123-456-7890 $|$ \href{mailto:x@x.com}{\underline{jake@su.edu}} $|$
    \href{https://linkedin.com/in/jake}{\underline{linkedin.com/in/jake}} $|$ \href{https://github.com/jake}{GitHub}
\end{center}
%-----------EDUCATION-----------
\section{Education}
  \resumeSubHeadingListStart
    \resumeSubheading
      {Southwestern University}{Georgetown, TX}
      {Bachelor of Arts in Computer Science, Minor in Business}{Aug. 2018 -- May 2021}
  \resumeSubHeadingListEnd
\section{Experience}
  \resumeSubHeadingListStart
    \resumeSubheading
      {Undergraduate Research Assistant}{June 2020 -- Present}
      {Texas A\&M University}{College Station, TX}
      \resumeItemListStart
        \resumeItem{Developed a REST API using FastAPI and PostgreSQL}
        \resumeItem{Explored ways to visualize \textbf{GitHub} data, 50\% faster}
      \resumeItemListEnd
  \resumeSubHeadingListEnd
\section{Projects}
    \resumeSubHeadingListStart
      \resumeProjectHeading
          {\textbf{Gitlytics} $|$ \emph{Python, Flask, React}}{June 2020 -- Present}
          \resumeItemListStart
            \resumeItem{Developed a full-stack web application}
          \resumeItemListEnd
    \resumeSubHeadingListEnd
\section{Technical Skills}
 \begin{itemize}[leftmargin=0.15in, label={}]
    \small{\item{
     \textbf{Languages}{: Java, Python, SQL (Postgres, MySQL)} \\
     \textbf{Developer Tools}{: Git, Docker}
    }}
 \end{itemize}
\end{document}
ignored`

func TestAPastedOverleafResume(t *testing.T) {
	r := Parse(overleaf)
	if len(r.Problems) != 0 {
		t.Errorf("problems: %+v", r.Problems)
	}
	want := resumedoc.Contact{Name: "Jake Ryan", Phone: "123-456-7890", Email: "jake@su.edu", Links: []string{"linkedin.com/in/jake", "github.com/jake"}}
	if !reflect.DeepEqual(r.Contact, want) {
		t.Errorf("contact = %+v", r.Contact)
	}
	d := r.Doc
	if s := d.Education; len(s) != 1 || s[0].Degree != "Bachelor of Arts in Computer Science, Minor in Business" ||
		s[0].Institution != "Southwestern University, Georgetown, TX" || s[0].Start != "Aug. 2018" || s[0].End != "May 2021" {
		t.Errorf("education = %+v", s)
	}
	if x := d.Experience; len(x) != 1 || x[0].Title != "Undergraduate Research Assistant" || x[0].Company != "Texas A&M University" ||
		x[0].Location != "College Station, TX" || x[0].End != "Present" || len(x[0].Bullets) != 2 ||
		x[0].Bullets[1] != "Explored ways to visualize **GitHub** data, 50% faster" {
		t.Errorf("experience = %+v", x)
	}
	if p := d.Projects; len(p) != 1 || p[0].Name != "Gitlytics" || len(p[0].Tech) != 3 || p[0].Date != "June 2020 – Present" || len(p[0].Bullets) != 1 {
		t.Errorf("projects = %+v", p)
	}
	if g := d.SkillGroups; len(g) != 2 || g[0].Label != "Languages" || len(g[0].Skills) != 3 || g[1].Skills[1] != "Docker" {
		t.Errorf("skills = %+v", g)
	}
	if d.Heading("skills") != "Technical Skills" {
		t.Errorf("heading = %q", d.Heading("skills"))
	}
	if Standalone(overleaf) != overleaf {
		t.Error("a whole LaTeX file must be exported as it is")
	}
}

func TestProblemsSayWhereAndNothingIsHidden(t *testing.T) {
	r := Parse("\\name{A}\n\\section{Experience}\nLost line\n\\role{Dev}{Acme}\n\\begin{itemize}\n\\item Did \\foo{things}\n\\section{Skills}\nGo, {Java")
	want := map[int]string{3: "Lost line", 4: "takes 5 parts", 5: "never ended", 6: "\\foo", 8: "never closed"}
	for line, text := range want {
		found := false
		for _, p := range r.Problems {
			found = found || p.Line == line && strings.Contains(p.Message, text)
		}
		if !found {
			t.Errorf("no problem %q on line %d: %+v", text, line, r.Problems)
		}
	}
	if len(r.Doc.Experience) != 1 || r.Doc.Experience[0].Bullets[0] != "Did things" || len(r.Doc.Skills) != 2 {
		t.Errorf("doc = %+v", r.Doc)
	}
}

func TestPlainLatexAndAccents(t *testing.T) {
	r := Parse("\\section*{Profile}\nCaf\\'e lover,\nna\\\"{i}ve 3$\\times$ faster % secret\nstill here\n\n\\section{Awards}\n\\begin{enumerate}\\item One \\item Two\\end{enumerate}\n\\section{Hobbies}\nChess\\\\Go")
	if r.Doc.Summary != "Café lover, naïve 3× faster still here" {
		t.Errorf("summary = %q", r.Doc.Summary)
	}
	if !reflect.DeepEqual(r.Doc.Achievements, []string{"One", "Two"}) || !reflect.DeepEqual(r.Doc.Extra[0].Text, []string{"Chess", "Go"}) || len(r.Problems) != 0 {
		t.Errorf("doc = %+v problems = %+v", r.Doc, r.Problems)
	}
}

func TestHugeOrBrokenSourcesAreReadQuickly(t *testing.T) {
	const size = 64 << 10
	start := time.Now()
	for _, part := range []string{"{", "}", "\\textbf{", "{\\item ", "\\role{", "\\begin{a}", "\n\n", "a "} {
		r := Parse(strings.Repeat(part, size/len(part)))
		if len(r.Problems) > maxProblems {
			t.Errorf("%q: %d problems", part, len(r.Problems))
		}
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("took %s", took)
	}
}

func FuzzParse(f *testing.F) {
	c, d := sample()
	f.Add(Write(c, d))
	f.Add(overleaf)
	f.Add("\\")
	f.Add("\\role{\\begin{\\item[")
	f.Fuzz(func(_ *testing.T, s string) {
		r := Parse(s)
		_ = Write(r.Contact, r.Doc)
		_, _ = resumedoc.HTML(r.Doc, r.Contact, resumedoc.Latex, r.Doc.Order(nil))
	})
}

func TestGoingBackToASectionKeepsItOne(t *testing.T) {
	r := Parse("\\section{Skills}\nGo\n\\section{Projects}\n\\project{A}{}{}\n\\skills{Tools}{Docker}\n\\section{Projects}\n\\project{B}{}{}\n" +
		"\\section{Skills}\n\\skills{More}{Kafka}")
	if len(r.Doc.Extra) != 0 || len(r.Doc.Sections) != 2 || len(r.Doc.Projects) != 2 || strings.Join(r.Doc.Skills, " ") != "Go Docker Kafka" {
		t.Errorf("doc = %+v", r.Doc)
	}
}

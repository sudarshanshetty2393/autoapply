package resumedoc

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// Rewrite is what the AI may change in a resume: the summary, the wording of each bullet (by BulletID) and the
// order of the skills. Companies, titles, dates and education are never rewritten.
type Rewrite struct {
	Summary string
	Skills  []string
	Bullets map[string]string
}

// Removed is a change the fact check turned down, with why, so the user sees what the AI tried.
type Removed struct {
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

// BulletID names a bullet for the AI: E2.1 is the first bullet of the second job, P1.3 the third of the first project.
func BulletID(section byte, item, bullet int) string {
	return fmt.Sprintf("%c%d.%d", section, item+1, bullet+1)
}

var (
	numberToken   = regexp.MustCompile(`\d[\d,]*(\.\d+)?`)
	wordToken     = regexp.MustCompile(`[\p{L}][\p{L}\p{N}+#./-]*`)
	sentenceBreak = regexp.MustCompile(`[.!?;:]\s+`)
	wordParts     = regexp.MustCompile(`[-/]`)
)

// numberWords are amounts written as words: they need the same backing as digits.
var numberWords = map[string]bool{}

// sentenceStarters may open a sentence with a capital without being a name.
var sentenceStarters = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`two three four five six seven eight nine ten eleven twelve fifteen twenty thirty fifty
	hundred hundreds thousand thousands lakh lakhs crore crores million millions billion billions dozen dozens double
	doubled triple tripled twice thrice tenfold half`) {
		numberWords[w] = true
	}
	for _, w := range strings.Fields(`a an the this these my our experience experienced skilled strong focus focused
	proficient background knowledge expertise hands-on solid good familiar comfortable seeking looking aspiring
	passionate currently also and with in on for as by over across from to
	built led ran wrote cut drove grew made set won took gave began brought taught sold kept held met put read spent
	sent found got hit bought chose drew fought knew lent let lost meant paid rose saw sought spoke stood struck told
	thought understood oversaw undertook rebuilt rewrote overcame withdrew`) {
		sentenceStarters[w] = true
	}
}

// facts is what the original resume states: its numbers, skills and words.
type facts struct {
	numbers map[string]bool // anywhere in the resume's sections (for the summary)
	skills  map[string]bool
	words   map[string]bool
	dict    *skills.Dictionary
}

func newFacts(orig Doc, origText string) facts {
	dict := skills.Default()
	f := facts{numbers: numbersIn(orig.Text()), skills: map[string]bool{}, words: map[string]bool{}, dict: dict}
	text := orig.Text() + "\n" + strings.Join(orig.Headings, "\n") + "\n" + origText
	for _, w := range wordToken.FindAllString(text, -1) {
		f.words[wordKey(w)] = true
	}
	named := append(append([]string{}, orig.Skills...), dict.Suggest(text, 0)...)
	for _, p := range orig.Projects {
		named = append(named, p.Tech...)
	}
	for _, s := range named {
		f.skills[strings.ToLower(dict.Normalize(s))] = true
	}

	return f
}

func numbersIn(text string) map[string]bool {
	out := map[string]bool{}
	for _, n := range numberToken.FindAllString(text, -1) {
		out[strings.ReplaceAll(n, ",", "")] = true
	}
	for _, w := range wordToken.FindAllString(strings.ToLower(text), -1) {
		if numberWords[w] {
			out[w] = true
		}
	}

	return out
}

// unsupported returns why a rewritten line claims something the original doesn't, or "" when it doesn't. Numbers
// (in digits or words) must be in source, the line it rewrites; skills and capitalised names anywhere in the resume.
func (f facts) unsupported(line string, source map[string]bool) string {
	for _, n := range numberToken.FindAllString(line, -1) {
		if !source[strings.ReplaceAll(n, ",", "")] {
			return fmt.Sprintf("the number %s isn't in the original line", n)
		}
	}
	for _, w := range wordToken.FindAllString(strings.ToLower(line), -1) {
		if numberWords[w] && !source[w] {
			return fmt.Sprintf("“%s” isn't in the original line", w)
		}
	}
	for _, s := range f.dict.Suggest(line, 0) {
		if !f.skills[strings.ToLower(f.dict.Normalize(s))] {
			return fmt.Sprintf("%s isn't in your resume", s)
		}
	}
	for _, sentence := range sentenceBreak.Split(line, -1) {
		for i, w := range wordToken.FindAllString(sentence, -1) {
			if name := f.unknownName(w, i == 0); name != "" {
				return fmt.Sprintf("“%s” isn't in your resume", name)
			}
		}
	}

	return ""
}

// unknownName returns the part of a word that looks like a name (it has a capital) and isn't in the resume. A
// sentence's first word may be capitalised just by grammar: it passes when it's a verb or a common opener.
func (f facts) unknownName(w string, first bool) string {
	for _, part := range wordParts.Split(w, -1) {
		if part == "" || !hasUpper(part) || f.words[wordKey(part)] {
			continue
		}
		lower := strings.ToLower(part)
		if first && (sentenceStarters[lower] || strings.HasSuffix(lower, "ed") || strings.HasSuffix(lower, "ing")) {
			continue
		}
		return part
	}

	return ""
}

// Apply builds the rewritten resume: every change the facts support, the original wording wherever they don't
// (with the reason in removed), no bullet or skill lost, and dates written one way.
func Apply(orig Doc, origText string, rw Rewrite) (Doc, []Removed) {
	f := newFacts(orig, origText)
	out := orig.Clone()
	removed := []Removed{}

	accept := func(original, proposed string, source map[string]bool) string {
		proposed = strings.TrimSpace(proposed)
		if proposed == "" || proposed == original {
			return original
		}
		if why := f.unsupported(proposed, source); why != "" {
			removed = append(removed, Removed{Text: proposed, Reason: why})
			return original
		}
		return proposed
	}

	out.Summary = accept(orig.Summary, rw.Summary, f.numbers)
	for i := range out.Experience {
		for j, b := range out.Experience[i].Bullets {
			out.Experience[i].Bullets[j] = accept(b, rw.Bullets[BulletID('E', i, j)], numbersIn(b))
		}
	}
	for i := range out.Projects {
		for j, b := range out.Projects[i].Bullets {
			out.Projects[i].Bullets[j] = accept(b, rw.Bullets[BulletID('P', i, j)], numbersIn(b))
		}
	}

	// the AI's order of skills, keeping only real skills the resume names, then any it left out
	seen := map[string]bool{}
	ordered := []string{}
	for i, s := range append(append([]string{}, rw.Skills...), orig.Skills...) {
		key := strings.ToLower(f.dict.Normalize(strings.TrimSpace(s)))
		fromOriginal := i >= len(rw.Skills)
		switch {
		case key == "" || seen[key]:
		case !fromOriginal && !f.skills[key]:
			removed = append(removed, Removed{Text: s, Reason: fmt.Sprintf("%s isn't a skill in your resume", s)})
		default:
			seen[key] = true
			ordered = append(ordered, strings.TrimSpace(s))
		}
	}
	out.Skills = ordered
	out.NormalizeDates()

	return out, removed
}

// Clone copies the doc, slices included.
func (d Doc) Clone() Doc {
	c := d
	c.Skills = append([]string{}, d.Skills...)
	c.Certifications = append([]string{}, d.Certifications...)
	c.Achievements = append([]string{}, d.Achievements...)
	c.Headings = append([]string{}, d.Headings...)
	c.Sections = append([]string{}, d.Sections...)
	c.Experience = make([]Role, len(d.Experience))
	for i, r := range d.Experience {
		r.Bullets = append([]string{}, r.Bullets...)
		c.Experience[i] = r
	}
	c.Projects = make([]Project, len(d.Projects))
	for i, p := range d.Projects {
		p.Tech, p.Bullets = append([]string{}, p.Tech...), append([]string{}, p.Bullets...)
		c.Projects[i] = p
	}
	c.Education = append([]School{}, d.Education...)

	return c
}

// wordKey compares words loosely: case, a trailing plural "s" and punctuation don't matter ("APIs" is "API").
func wordKey(w string) string {
	w = strings.ToLower(strings.TrimRight(w, ".,/-"))
	if len(w) > 3 && strings.HasSuffix(w, "s") {
		w = w[:len(w)-1]
	}

	return w
}

func hasUpper(w string) bool {
	for _, r := range w {
		if unicode.IsUpper(r) {
			return true
		}
	}

	return false
}

package resumedoc

import (
	"fmt"
	"maps"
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
	sentenceBreak = regexp.MustCompile(`[.!?]\s+`)
	wordParts     = regexp.MustCompile(`[-/]`)
)

// numberWords are amounts written as words: they need the same backing as digits.
var numberWords = map[string]bool{}

// sentenceStarters may open a sentence with a capital without being a name.
var sentenceStarters = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`two three four five six seven eight nine ten eleven twelve fifteen twenty thirty fifty
	hundred hundreds thousand thousands lakh lakhs crore crores million millions billion billions dozen dozens double
	doubled triple tripled quadrupled twice thrice tenfold fold half halved halve`) {
		numberWords[w] = true
	}
	for _, w := range strings.Fields(`a an the this these my our experience experienced skilled strong focus focused
	proficient background knowledge expertise hands-on solid good familiar comfortable seeking looking aspiring
	passionate currently also and with in on for as by over across from to has have had is are was were be been
	can will would worked helped responsible involved participated assisted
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
	text    string          // the whole original, lower case
	lower   map[string]bool // words the original writes in lower case
	dict    *skills.Dictionary
}

var parenthetical = regexp.MustCompile(`\s*\([^)]*\)`)

// writes: the original has this phrase as whole words ("helm" is not in "overwhelmed").
func (f facts) writes(phrase string) bool {
	re, err := regexp.Compile(`(^|[^\pL\pN])` + regexp.QuoteMeta(strings.ToLower(phrase)) + `([^\pL\pN]|$)`)
	return err == nil && re.MatchString(f.text)
}

// isSkill: a skill of the resume's own (in its skills, the user's confirmed skills, a project's tools, or one the
// dictionary finds in it), also without a note in brackets. Stricter than hasSkill: an employer or a city named in
// the resume is not a skill.
func (f facts) isSkill(s string) bool {
	for _, name := range []string{s, parenthetical.ReplaceAllString(s, "")} {
		if name = strings.TrimSpace(name); name != "" && f.skills[strings.ToLower(f.dict.Normalize(name))] {
			return true
		}
	}

	return false
}

// hasSkill: the resume shows this skill, by name (as the dictionary knows it), as written anywhere in it, or without
// a note in brackets ("Go (Golang)" is Go).
func (f facts) hasSkill(s string) bool {
	s = strings.TrimSpace(s)
	for _, name := range []string{s, parenthetical.ReplaceAllString(s, "")} {
		name = strings.TrimSpace(name)
		if name != "" && (f.skills[strings.ToLower(f.dict.Normalize(name))] || f.writes(name)) {
			return true
		}
	}

	return false
}

func newFacts(orig Doc, origText string, known []string) facts {
	dict := skills.Default()
	f := facts{numbers: numbersIn(orig.Text()), skills: map[string]bool{}, words: map[string]bool{}, dict: dict}
	text := orig.Text() + "\n" + strings.Join(orig.Headings, "\n") + "\n" + origText + "\n" + strings.Join(known, "\n")
	f.text = strings.ToLower(text)
	f.lower = map[string]bool{}
	for _, w := range lowerWord.FindAllString(text, -1) {
		f.lower[w] = true
	}
	for _, w := range wordToken.FindAllString(text, -1) {
		f.words[wordKey(w)] = true
		for _, part := range wordParts.Split(w, -1) { // "Event-Driven" also stands for "Event" and "Driven"
			f.words[wordKey(part)] = true
		}
	}
	// the skills the user confirmed are facts too, like the ones the resume names
	named := append(append(append([]string{}, orig.Skills...), known...), dict.Suggest(text, 0)...)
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
	for _, w := range numberWordsIn(text) {
		out[w] = true
	}

	return out
}

// numberWordsIn lists the amounts written as words, also inside hyphenated words ("ten-fold", "multi-million").
func numberWordsIn(text string) []string {
	out := []string{}
	for _, w := range wordToken.FindAllString(strings.ToLower(text), -1) {
		for _, part := range wordParts.Split(w, -1) {
			if numberWords[part] {
				out = append(out, part)
			}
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
	for _, w := range numberWordsIn(line) {
		if !source[w] {
			return fmt.Sprintf("“%s” isn't in the original line", w)
		}
	}
	for _, s := range f.dict.Suggest(line, 0) {
		if !f.hasSkill(s) {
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
// sentence's first word is capitalised by grammar: it passes when it reads as an ordinary word (a common opener, a
// verb form like "Has", "Built", "Optimized", or a word the resume uses in lower case), not as a name.
func (f facts) unknownName(w string, first bool) string {
	for i, part := range wordParts.Split(w, -1) {
		if part == "" || !hasUpper(part) || f.words[wordKey(part)] {
			continue
		}
		if first && i == 0 && f.ordinaryWord(part) {
			continue
		}
		return part
	}

	return ""
}

const minStem = 3

var lowerWord = regexp.MustCompile(`\b[a-z][a-z-]*\b`)

// ordinaryWord: a capitalised word that isn't a name (its only capital is the first letter, and it is a common
// opener, a verb form, or written in lower case in the resume).
func (f facts) ordinaryWord(w string) bool {
	if hasUpper(w[1:]) {
		return false // "AWS", "PayPal"
	}
	lower := strings.ToLower(w)
	if sentenceStarters[lower] || f.lower[lower] || IsActionVerb(lower) {
		return true
	}
	// a verb form of a word the resume uses ("Manages" from "managed", "Designs" from "designed"); a name with a
	// verb-like ending ("Hughes", "Boeing") has no such stem in the resume
	for _, suffix := range []string{"ing", "ed", "es", "s"} {
		stem, ok := strings.CutSuffix(lower, suffix)
		if !ok || len(stem) < minStem {
			continue
		}
		for _, form := range []string{stem, stem + "e", stem + "ed", stem + "d", stem + "ing", stem + "s", stem + "es"} {
			if f.lower[form] || f.words[wordKey(form)] {
				return true
			}
		}
	}

	return false
}

// Apply builds the rewritten resume: every change the facts support, the original wording wherever they don't
// (with the reason in removed), no bullet or skill lost, and dates written one way.
//
// known are skills the user confirmed for this resume: facts as much as what the resume says.
func Apply(orig Doc, origText string, rw Rewrite, known ...string) (Doc, []Removed) {
	f := newFacts(orig, origText, known)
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
		fromOriginal := i >= len(rw.Skills)
		name := strings.TrimSpace(s)
		if !fromOriginal { // the AI's entry, without any note it added in brackets ("Kafka (expert)")
			name = strings.TrimSpace(parenthetical.ReplaceAllString(name, ""))
		}
		key := strings.ToLower(f.dict.Normalize(name))
		switch {
		case key == "" || seen[key]:
		case !fromOriginal && !f.isSkill(name):
			removed = append(removed, Removed{Text: s, Reason: fmt.Sprintf("%s isn't a skill in your resume", s)})
		default:
			seen[key] = true
			ordered = append(ordered, name)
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
	c.SkillGroups = nil
	for _, g := range d.SkillGroups {
		g.Skills = append([]string{}, g.Skills...)
		c.SkillGroups = append(c.SkillGroups, g)
	}
	c.Titles = maps.Clone(d.Titles)
	c.Extra = nil
	for _, e := range d.Extra {
		e.Text, e.Items = append([]string{}, e.Text...), append([]string{}, e.Items...)
		c.Extra = append(c.Extra, e)
	}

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

// CheckText fact-checks prose about the candidate (a letter, a message) sentence by sentence: one that claims a
// number, skill, name or employer the resume doesn't have is taken out. known are skills the user confirmed. It
// returns the text left and what went.
func CheckText(orig Doc, origText string, text string, known []string, about About) (string, []string) {
	check := newProse(orig, origText, known, about)
	removed, paragraphs := []string{}, []string{}
	text = spacedThousands.ReplaceAllString(text, "$1,$2")
	for _, p := range strings.Split(text, "\n") {
		kept := []string{}
		for _, sentence := range sentences(p) {
			if check.supported(sentence) {
				kept = append(kept, sentence)
			} else {
				removed = append(removed, sentence)
			}
		}
		if line := strings.Join(kept, " "); line != "" {
			paragraphs = append(paragraphs, line)
		}
	}

	return strings.Join(paragraphs, "\n\n"), removed
}

const maxFactDigits = 7

// "20 000" is 20,000
var spacedThousands = regexp.MustCompile(`\b(\d{1,3})[ \x{202f}\x{2009}\x{00a0}](\d{3})\b`)

// proseWords are capitalised in prose by grammar, not because they name something.
var proseWords = strings.Fields(`I I'm I've I'd I'll I’m I’ve I’d I’ll My Me We Our You Your They Their It It's It’s Its This
	That These Those The A An In At On For From With Without As By To Of And But So Or If When While Where Since After Before
	During Through Over Across Both Each Most Much Many Some One Beyond Alongside Outside Within Before Because Although Though
	Even Still Also Here There What Which Who How Why Would Could Can Is Are Was Were Do Does Did Have Has Had Not No Yes
	Happy Glad Please Thank Thanks Currently Recently Previously Today Now Then Earlier Lately Along Working Being Having
	Doing Seeing Moving Learning Applying Hoping Looking Open Either Any All More Alternatively Otherwise LinkedIn India`)

var sentenceEnd = regexp.MustCompile(`[.!?]\s+`)

// sentences splits a paragraph into its sentences, punctuation kept.
func sentences(p string) []string {
	out := []string{}
	p = strings.TrimSpace(p)
	for p != "" {
		at := sentenceEnd.FindStringIndex(p)
		if at == nil {
			return append(out, p)
		}
		out = append(out, p[:at[0]+1])
		p = p[at[1]:]
	}

	return out
}

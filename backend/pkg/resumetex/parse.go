// Package resumetex reads and writes resumes as LaTeX-style source: a few resume commands (\role, \project, \school,
// \skills…), plain LaTeX around them, and the commands of common Overleaf resume templates. It never runs TeX: the
// source becomes a resumedoc.Doc, printed like every other resume. Anything it can't read is reported, not hidden.
package resumetex

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// Problem levels.
const (
	Error   = "ERROR"   // the source is broken here
	Warning = "WARNING" // left out or read as plain text
)

// Problem is something in the source the user should look at.
type Problem struct {
	Line    int    `json:"line"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

const maxProblems = 50

// Resume is what a source says.
type Resume struct {
	Contact  resumedoc.Contact
	Doc      resumedoc.Doc
	Problems []Problem
}

// args is how many {…} each block command takes. Commands with 0 end the text before them and are otherwise skipped.
var blockArgs = map[string]int{
	"name": 1, "email": 1, "phone": 1, "location": 1, "link": 1,
	"section": 1, "ownsection": 1, "role": 5, "project": 3, "school": 5, "skills": 2, "item": 0, "begin": 1, "end": 1, //nolint:mnd // counts
	// common templates
	"resumeSubheading": 4, "resumeSubSubheading": 2, "resumeProjectHeading": 2, "resumeItem": 1, "resumeSubItem": 1, //nolint:mnd // counts
	"resumeItemListStart": 0, "resumeItemListEnd": 0, "resumeSubHeadingListStart": 0, "resumeSubHeadingListEnd": 0,
	"cventry": 6, "cvitem": 2, //nolint:mnd // counts
}

// layoutArgs are commands about looks only: skipped with their arguments, since the template decides the looks.
var layoutArgs = map[string]int{
	"vspace": 1, "hspace": 1, "setlength": 2, "addtolength": 2, "pagestyle": 1, "thispagestyle": 1, "fancyhf": 1, //nolint:mnd // counts
	"titleformat": 5, "titlespacing": 4, "usepackage": 1, "documentclass": 1, "input": 1, "color": 1, "fontsize": 2, //nolint:mnd // counts
	"hypersetup": 1, "urlstyle": 1, "label": 1, "geometry": 1, "definecolor": 3, "newcommand": 2, "renewcommand": 2, //nolint:mnd // counts
	"rule": 2, "linespread": 1, "setlist": 1, "faIcon": 1, "colorbox": 1, "moderncvstyle": 1, "moderncvcolor": 1, //nolint:mnd // counts
}

// maxRereads bounds, per character, how often broken nesting is read again; maxOption how long a […] may be.
const (
	maxRereads = 40
	maxOption  = 1000
)

type parser struct {
	src      []rune
	pos      int
	out      Resume
	section  string // section key, "" in the header
	header   []string
	item     *string // where a running \item's text goes
	itemOpen bool
	envs     []env
	titled   map[string]bool
	closes   []int // for each {, where it is closed (-1: never)
	blocks   []int // for each position, where the next block command starts
	depth    int   // how deep inline commands are nested
	steps    int   // how much more may be read looking for closing braces; only a broken source runs out
}

type env struct {
	name string
	line int
}

// Parse reads a source. It always returns what it could read.
func Parse(source string) Resume {
	p := &parser{src: []rune(strings.ReplaceAll(source, "\r\n", "\n")), titled: map[string]bool{}}
	p.out.Contact.Links = []string{}
	p.out.Problems = []Problem{}
	p.out.Doc = resumedoc.Doc{
		Skills: []string{}, Experience: []resumedoc.Role{}, Projects: []resumedoc.Project{}, Education: []resumedoc.School{},
		Certifications: []string{}, Achievements: []string{}, Headings: []string{}, Sections: []string{},
	}
	if i := indexOf(p.src, `\begin{document}`); i >= 0 { // a whole LaTeX file: what comes before is its setup
		p.pos = i + len(`\begin{document}`)
	}
	if i := indexOf(p.src, `\end{document}`); i >= p.pos {
		p.src = p.src[:i]
	}
	p.scan()
	p.run()
	p.finish()

	return p.out
}

// scan finds every closing brace and block command in one pass, so no source takes long to read.
func (p *parser) scan() {
	n := len(p.src)
	p.steps = maxRereads*n + maxProblems
	p.closes, p.blocks = make([]int, n), make([]int, n+1)
	for i := range p.closes {
		p.closes[i] = -1
	}
	open := []int{}
	starts := make([]bool, n)
	for i := p.pos; i < n; i++ {
		switch p.src[i] {
		case '\\':
			name, _ := commandAt(p.src, i)
			_, starts[i] = blockArgs[name]
			i++
		case '%':
			for i < n && p.src[i] != '\n' {
				i++
			}
		case '{':
			open = append(open, i)
		case '}':
			if len(open) > 0 {
				p.closes[open[len(open)-1]] = i
				open = open[:len(open)-1]
			}
		}
	}
	p.blocks[n] = n
	for i := n - 1; i >= 0; i-- {
		p.blocks[i] = p.blocks[i+1]
		if starts[i] {
			p.blocks[i] = i
		}
	}
}

func indexOf(src []rune, what string) int {
	w := []rune(what)
	comment := false
	for i := 0; i+len(w) <= len(src); i++ {
		switch {
		case src[i] == '\n':
			comment = false
		case src[i] == '%' && (i == 0 || src[i-1] != '\\'):
			comment = true
		}
		if !comment && string(src[i:i+len(w)]) == what {
			return i
		}
	}

	return -1
}

func (p *parser) line(pos int) int {
	n := 1
	for _, r := range p.src[:min(pos, len(p.src))] {
		if r == '\n' {
			n++
		}
	}

	return n
}

func (p *parser) problem(pos int, level string, format string, a ...any) {
	if len(p.out.Problems) < maxProblems {
		p.out.Problems = append(p.out.Problems, Problem{Line: p.line(pos), Level: level, Message: fmt.Sprintf(format, a...)})
	}
}

// run splits the source into block commands and the text between them.
func (p *parser) run() {
	start := p.pos
	flush := func() {
		if start < p.pos {
			p.text(p.src[start:p.pos], start)
		}
	}
	for p.pos < len(p.src) {
		switch r := p.src[p.pos]; {
		case r == '%':
			flush()
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
			start = p.pos
		case r == '\n' && p.blankAhead():
			flush()
			for p.pos < len(p.src) && isSpace(p.src[p.pos]) {
				p.pos++
			}
			start = p.pos
		case r == '{': // an inline group stays with its text, unless it holds block commands
			end := p.closes[p.pos]
			switch {
			case end < 0:
				p.problem(p.pos, Error, "This { is never closed")
				p.pos++
			case p.blocks[p.pos] < end:
				p.pos++
			default:
				p.pos = end + 1
			}
		case r == '\\' && p.pos+1 < len(p.src):
			name, after := commandAt(p.src, p.pos)
			n, block := blockArgs[name]
			skip, layout := layoutArgs[name]
			switch {
			case block:
				flush()
				p.block(name, n, after)
				start = p.pos
			case layout:
				flush()
				p.pos = after
				p.take(name, skip, false)
				start = p.pos
			default:
				p.pos = max(after, p.pos+2) //nolint:mnd // a backslash and what it escapes
			}
		default:
			p.pos++
		}
	}
	p.pos = min(p.pos, len(p.src))
	flush()
}

func (p *parser) blankAhead() bool {
	for i := p.pos + 1; i < len(p.src); i++ {
		if p.src[i] == '\n' {
			return true
		}
		if !isSpace(p.src[i]) {
			return false
		}
	}

	return false
}

// commandAt reads the command name at a backslash, and where it ends (a star belongs to it).
func commandAt(src []rune, pos int) (string, int) {
	i := pos + 1
	for i < len(src) && (src[i] >= 'a' && src[i] <= 'z' || src[i] >= 'A' && src[i] <= 'Z') {
		i++
	}
	name := string(src[pos+1 : i])
	if name != "" && i < len(src) && src[i] == '*' {
		i++
	}

	return name, i
}

// matching is where the { at pos is closed, or -1.
func (p *parser) matching(src []rune, pos int) int {
	depth := 0
	for i := pos; i < len(src) && p.steps > 0; i++ {
		p.steps--
		switch src[i] {
		case '\\':
			i++
		case '%':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}

	return -1
}

// take reads up to n {…} arguments at the current position ([…] options are skipped).
func (p *parser) take(name string, n int, must bool) []string { //nolint:gocyclo // one scan, clearer in one place
	at := p.pos
	args := make([]string, 0, n)
	for {
		i := p.pos
		newlines := 0
		for i < len(p.src) && isSpace(p.src[i]) {
			if p.src[i] == '\n' {
				newlines++
			}
			i++
		}
		if i >= len(p.src) || newlines > 1 {
			break
		}
		if p.src[i] == '[' && (len(args) == 0 || !must || name == "begin") {
			end := i
			for end < len(p.src) && end-i < maxOption && p.src[end] != ']' && p.src[end] != '\n' {
				end++
			}
			if end >= len(p.src) || p.src[end] != ']' {
				break
			}
			p.pos = end + 1
			continue
		}
		if len(args) == n {
			break
		}
		if !must && p.src[i] == '\\' && len(args) == 0 && n > 1 { // \setlength\parindent{0pt}
			_, p.pos = commandAt(p.src, i)
			args = append(args, "")
			continue
		}
		if p.src[i] != '{' {
			break
		}
		end := p.closes[i]
		if end < 0 {
			p.problem(i, Error, "This { is never closed")
			p.pos = i + 1
			break
		}
		args = append(args, string(p.src[i+1:end]))
		p.pos = end + 1
	}
	if must && len(args) < n {
		p.problem(at, Error, "\\%s takes %d parts in { }, this one has %d", name, n, len(args))
	}
	for len(args) < n {
		args = append(args, "")
	}

	return args
}

func (p *parser) inlineAt(s string, pos int) string {
	return p.inline([]rune(s), pos)
}

func (p *parser) block(name string, n int, after int) { //nolint:gocyclo,funlen // one case per command
	at := p.pos
	p.pos = after
	if name == "item" { // \item[label]
		p.take(name, 0, true)
		p.startItem(at)
		return
	}
	raw := p.take(name, n, true)
	arg := make([]string, len(raw))
	for i, a := range raw {
		if name != "begin" && name != "end" {
			arg[i] = p.inlineAt(a, at)
		}
	}
	p.itemOpen = false
	d, c := &p.out.Doc, &p.out.Contact

	switch name {
	case "name":
		c.Name = plain(arg[0])
	case "email":
		c.Email = plain(arg[0])
	case "phone":
		c.Phone = plain(arg[0])
	case "location":
		c.Location = plain(arg[0])
	case "link":
		if l := cleanLink(plain(arg[0])); l != "" {
			c.Links = append(c.Links, l)
		}
	case "section":
		p.startSection(plain(arg[0]), at)
	case "ownsection":
		p.ownSection(plain(arg[0]))
	case "begin":
		if len(p.envs) < maxProblems {
			p.envs = append(p.envs, env{raw[0], p.line(at)})
		}
		if raw[0] == "tabular" || raw[0] == "tabularx" || raw[0] == "tabular*" {
			p.skipGroups()
		}
	case "end":
		p.endEnv(raw[0], at)
	case "role":
		p.need(resumedoc.SectionExperience, "Experience")
		d.Experience = append(d.Experience, resumedoc.Role{
			Title: arg[0], Company: arg[1], Location: arg[2], Start: plain(arg[3]), End: plain(arg[4]), Bullets: []string{},
		})
	case "project":
		p.need(resumedoc.SectionProjects, "Projects")
		d.Projects = append(d.Projects, resumedoc.Project{Name: arg[0], Tech: list(arg[1]), Date: plain(arg[2]), Bullets: []string{}})
	case "school":
		p.need(resumedoc.SectionEducation, "Education")
		d.Education = append(d.Education, resumedoc.School{
			Degree: arg[0], Institution: arg[1], Start: plain(arg[2]), End: plain(arg[3]), Grade: arg[4],
		})
	case "skills":
		p.need(resumedoc.SectionSkills, "Skills")
		p.addSkills(plain(arg[0]), arg[1])
	case "resumeSubheading":
		p.subheading(arg, at)
	case "resumeSubSubheading":
		p.subheading([]string{arg[0], arg[1], "", ""}, at)
	case "resumeProjectHeading":
		title, tech, _ := strings.Cut(arg[0], "|")
		p.need(resumedoc.SectionProjects, "Projects")
		d.Projects = append(d.Projects, resumedoc.Project{
			Name: strings.TrimSpace(plain(title)), Tech: list(plain(tech)), Date: plain(arg[1]), Bullets: []string{},
		})
	case "resumeItem", "resumeSubItem":
		p.startItem(at)
		p.itemText(arg[0])
		p.itemOpen = false
	case "cventry": // years, title, employer, city, grade, description
		p.cventry(arg, at)
	case "cvitem":
		if p.section == resumedoc.SectionSkills {
			p.addSkills(plain(arg[0]), arg[1])
		} else {
			p.startItem(at)
			p.itemText(strings.TrimPrefix(plain(arg[0])+": ", ": ") + arg[1])
			p.itemOpen = false
		}
	}
}

func (p *parser) skipGroups() {
	for p.pos < len(p.src) && p.src[p.pos] == '{' {
		end := p.closes[p.pos]
		if end < 0 {
			return
		}
		p.pos = end + 1
	}
}

func (p *parser) endEnv(name string, at int) {
	for i := len(p.envs) - 1; i >= 0; i-- {
		if p.envs[i].name == name {
			p.envs = append(p.envs[:i], p.envs[i+1:]...)
			return
		}
	}
	p.problem(at, Error, "\\end{%s} has no \\begin{%s} before it", name, name)
}

// need puts an entry in its section when the source gives it outside one.
func (p *parser) need(key string, title string) {
	switch {
	case p.section == key:
	case p.titled[key]: // back to a section written earlier
		p.section, p.itemOpen = key, false
	default:
		p.startSection(title, p.pos)
	}
}

var sectionNames = map[string][]string{
	resumedoc.SectionSummary:        {"summary", "profile", "objective", "about"},
	resumedoc.SectionExperience:     {"experience", "employment", "work history", "internship"},
	resumedoc.SectionProjects:       {"project"},
	resumedoc.SectionEducation:      {"education", "academic"},
	resumedoc.SectionSkills:         {"skill", "technologies", "tech stack"},
	resumedoc.SectionCertifications: {"certification", "certificate"},
	resumedoc.SectionAchievements:   {"achievement", "award", "honor", "honour"},
}

// sectionKey is the usual section a heading names, or "" for one of the user's own.
func sectionKey(title string) string {
	t := strings.ToLower(title)
	for _, key := range resumedoc.AllSections {
		for _, w := range sectionNames[key] {
			if strings.Contains(t, w) {
				return key
			}
		}
	}

	return ""
}

// entries are the commands that add a job, a project or a school.
var entries = map[string]bool{
	"role": true, "project": true, "school": true, "resumeSubheading": true, "resumeSubSubheading": true,
	"resumeProjectHeading": true, "cventry": true,
}

// hasEntries: the section that starts here holds entries, not just text and bullets.
func (p *parser) hasEntries() bool {
	for i := p.blocks[min(p.pos, len(p.src))]; i < len(p.src); i = p.blocks[i+1] {
		name, _ := commandAt(p.src, i)
		if name == "section" || name == "ownsection" {
			return false
		}
		if entries[name] {
			return true
		}
	}

	return false
}

// ownSection starts a section of the user's own, whatever its title says ("Volunteer experience" isn't a job).
func (p *parser) ownSection(title string) {
	d := &p.out.Doc
	p.itemOpen = false
	d.Extra = append(d.Extra, resumedoc.Extra{Title: title, Text: []string{}, Items: []string{}})
	p.section = resumedoc.ExtraKey(len(d.Extra) - 1)
	d.Sections = append(d.Sections, p.section)
}

func (p *parser) startSection(title string, at int) {
	d := &p.out.Doc
	p.itemOpen = false
	key := sectionKey(title)
	if p.titled[key] && strings.EqualFold(title, d.Heading(key)) { // the same heading twice is one section
		p.section = key
		return
	}
	if key == "" || p.titled[key] {
		// one of their own, or a second heading for the same kind ("Projects" and "Open source projects")
		if key != "" && p.hasEntries() { // jobs, projects and schools are kept in one section each
			p.section = key
			p.problem(at, Warning, "%s is shown under %s", title, d.Heading(key))
			return
		}
		p.ownSection(title)
		return
	}
	p.section = key
	p.titled[key] = true
	d.Sections = append(d.Sections, key)
	if !strings.EqualFold(title, d.Heading(key)) && title != "" {
		if d.Titles == nil {
			d.Titles = map[string]string{}
		}
		d.Titles[key] = title
	}
}

func (p *parser) addSkills(label string, skills string) {
	d := &p.out.Doc
	names := list(plain(skills))
	if len(names) == 0 {
		return
	}
	d.SkillGroups = append(d.SkillGroups, resumedoc.SkillGroup{Label: strings.TrimRight(label, ": "), Skills: names})
	d.Skills = append(d.Skills, names...)
}

// subheading reads \resumeSubheading{a}{b}{c}{d}: templates differ in where the dates and the company go.
func (p *parser) subheading(arg []string, at int) {
	d := &p.out.Doc
	first, second, place, dates := arg[0], arg[2], arg[3], arg[1]
	if !hasDate(dates) && hasDate(arg[3]) { // {company}{place}{title}{dates}
		first, second, place, dates = arg[2], arg[0], arg[1], arg[3]
	} else if !hasDate(dates) && dates != "" {
		place, dates = joinText(", ", dates, place), ""
	}
	start, end := splitDates(plain(dates))
	switch p.section {
	case resumedoc.SectionEducation:
		if hasDate(arg[1]) { // {school}{dates}{degree}{place}
			first, second = second, first
		}
		d.Education = append(d.Education, resumedoc.School{
			Degree: plain(first), Institution: joinText(", ", plain(second), plain(place)), Start: start, End: end,
		})
	case resumedoc.SectionProjects:
		d.Projects = append(d.Projects, resumedoc.Project{
			Name: plain(first), Tech: list(plain(second)), Date: joinText(" – ", start, end), Bullets: []string{},
		})
	default:
		if p.section != resumedoc.SectionExperience {
			p.problem(at, Warning, "This entry is outside a section, so it went under Experience")
			p.need(resumedoc.SectionExperience, "Experience")
		}
		d.Experience = append(d.Experience, resumedoc.Role{
			Title: plain(first), Company: plain(second), Location: plain(place), Start: start, End: end, Bullets: []string{},
		})
	}
}

func (p *parser) cventry(arg []string, at int) {
	start, end := splitDates(plain(arg[0]))
	d := &p.out.Doc
	if p.section == resumedoc.SectionEducation {
		d.Education = append(d.Education, resumedoc.School{
			Degree: arg[1], Institution: joinText(", ", arg[2], arg[3]), Start: start, End: end, Grade: joinText(" · ", arg[4], arg[5]),
		})
		return
	}
	p.need(resumedoc.SectionExperience, "Experience")
	d.Experience = append(d.Experience, resumedoc.Role{
		Title: arg[1], Company: arg[2], Location: arg[3], Start: start, End: end, Bullets: []string{},
	})
	if arg[5] != "" {
		p.startItem(at)
		p.itemText(arg[5])
		p.itemOpen = false
	}
}

func joinText(sep string, parts ...string) string {
	kept := []string{}
	for _, s := range parts {
		if s = strings.TrimSpace(s); s != "" {
			kept = append(kept, s)
		}
	}

	return strings.Join(kept, sep)
}

var (
	yearIn     = regexp.MustCompile(`(?i)\b(19|20)\d{2}\b|\bpresent\b|\bcurrent\b|\bongoing\b|'\d{2}\b`)
	dateSplit  = regexp.MustCompile(`\s*(?:–|—|\s-\s|\bto\b)\s*`)
	emailIn    = regexp.MustCompile(`[^\s@]+@[^\s@]+\.[^\s@]+`)
	phoneIn    = regexp.MustCompile(`^[+()\d][\d\s()+.-]{7,}$`)
	linkIn     = regexp.MustCompile(`(?i)^(https?://)?([a-z0-9-]+\.)+[a-z]{2,}(/\S*)?$`)
	linkPrefix = regexp.MustCompile(`(?i)^(https?://)?(www\.)?`)
	headerCut  = regexp.MustCompile(`\n|\||•|·|◦|⋄`)
)

func hasDate(s string) bool { return yearIn.MatchString(s) }

func splitDates(s string) (string, string) {
	parts := dateSplit.Split(strings.TrimSpace(s), 2) //nolint:mnd // from and to
	if len(parts) == 1 {
		return "", strings.TrimSpace(parts[0])
	}

	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func cleanLink(s string) string {
	return strings.TrimRight(linkPrefix.ReplaceAllString(strings.TrimSpace(s), ""), "/")
}

// startItem opens a bullet where the current section keeps them.
func (p *parser) startItem(at int) {
	d := &p.out.Doc
	p.item = nil
	add := func(l *[]string) {
		*l = append(*l, "")
		p.item = &(*l)[len(*l)-1]
	}
	switch p.section {
	case resumedoc.SectionExperience:
		if n := len(d.Experience); n > 0 {
			add(&d.Experience[n-1].Bullets)
		}
	case resumedoc.SectionProjects:
		if n := len(d.Projects); n > 0 {
			add(&d.Projects[n-1].Bullets)
		}
	case resumedoc.SectionCertifications:
		add(&d.Certifications)
	case resumedoc.SectionAchievements:
		add(&d.Achievements)
	case resumedoc.SectionSkills, resumedoc.SectionSummary, resumedoc.SectionEducation, "":
		// their items are read as lines of text
	default:
		if e := d.ExtraOf(p.section); e != nil {
			add(&e.Items)
		}
	}
	if p.item == nil && (p.section == resumedoc.SectionExperience || p.section == resumedoc.SectionProjects) && !p.listOfEntries() {
		p.problem(at, Warning, "This bullet isn't shown: put it after a \\role or a \\project")
	}
	p.itemOpen = true
}

// listOfEntries: templates wrap whole entries in an itemize, whose \item holds the entry's own command.
func (p *parser) listOfEntries() bool {
	for i := p.pos; i < len(p.src); i++ {
		if isSpace(p.src[i]) {
			continue
		}
		if p.src[i] != '\\' {
			return false
		}
		name, _ := commandAt(p.src, i)
		_, block := blockArgs[name]

		return block
	}

	return false
}

func (p *parser) itemText(text string) {
	if p.item == nil {
		p.sectionText(text, p.pos)
		return
	}
	*p.item = strings.TrimSpace(*p.item + " " + oneLine(text))
}

func (p *parser) text(src []rune, at int) {
	text := p.inline(src, at)
	if strings.TrimSpace(text) == "" {
		return
	}
	if p.itemOpen && p.item != nil {
		p.itemText(text)
		return
	}
	p.sectionText(text, at)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// sectionText is text outside a bullet: the header's contact line, a summary, skills, or lines of a section.
func (p *parser) sectionText(text string, at int) { //nolint:gocyclo // one case per section
	d := &p.out.Doc
	for i := 0; i < len(p.src) && at < len(p.src) && isSpace(p.src[at]); i++ {
		at++
	}
	switch p.section {
	case "":
		p.header = append(p.header, text)
	case resumedoc.SectionSummary:
		d.Summary = strings.TrimSpace(d.Summary + " " + oneLine(text))
	case resumedoc.SectionSkills:
		for _, l := range strings.Split(text, "\n") {
			l = strings.TrimSpace(plain(l))
			label, rest, labelled := strings.Cut(l, ":")
			if !labelled {
				label, rest = "", l
			}
			p.addSkills(label, rest)
		}
	case resumedoc.SectionCertifications, resumedoc.SectionAchievements:
		into := &d.Certifications
		if p.section == resumedoc.SectionAchievements {
			into = &d.Achievements
		}
		for _, l := range strings.Split(text, "\n") {
			if l = oneLine(l); l != "" {
				*into = append(*into, l)
			}
		}
	case resumedoc.SectionEducation:
		if n := len(d.Education); n > 0 {
			d.Education[n-1].Grade = joinText(" · ", d.Education[n-1].Grade, oneLine(text))
			return
		}
		p.lost(text, at, "\\school")
	case resumedoc.SectionExperience:
		if n := len(d.Experience); n > 0 {
			d.Experience[n-1].Bullets = append(d.Experience[n-1].Bullets, oneLine(text))
			return
		}
		p.lost(text, at, "\\role")
	case resumedoc.SectionProjects:
		if n := len(d.Projects); n > 0 {
			d.Projects[n-1].Bullets = append(d.Projects[n-1].Bullets, oneLine(text))
			return
		}
		p.lost(text, at, "\\project")
	default:
		if e := d.ExtraOf(p.section); e != nil {
			for _, l := range strings.Split(text, "\n") {
				if l = oneLine(l); l != "" {
					e.Text = append(e.Text, l)
				}
			}
		}
	}
}

func (p *parser) lost(text string, at int, command string) {
	const shown = 40
	t := []rune(oneLine(plain(text)))
	if len(t) > shown {
		t = append(t[:shown], '…')
	}
	p.problem(at, Warning, "“%s” isn't shown: put it in a %s{…}", string(t), command)
}

// finish reads the header of templates without \name and closes what was left open.
func (p *parser) finish() {
	for _, e := range p.envs {
		if len(p.out.Problems) < maxProblems {
			p.out.Problems = append(p.out.Problems, Problem{Line: e.line, Level: Error, Message: fmt.Sprintf("\\begin{%s} is never ended", e.name)})
		}
	}
	c := &p.out.Contact
	for _, part := range headerCut.Split(strings.Join(p.header, "\n"), -1) {
		part = strings.Trim(oneLine(plain(part)), " ,")
		switch {
		case part == "":
		case emailIn.MatchString(part):
			if c.Email == "" {
				c.Email = emailIn.FindString(part)
			}
		case phoneIn.MatchString(part):
			if c.Phone == "" {
				c.Phone = part
			}
		case linkIn.MatchString(part):
			c.Links = append(c.Links, cleanLink(part))
		case c.Name == "":
			c.Name = part
		case c.Location == "":
			c.Location = part
		}
	}
	d := &p.out.Doc
	for i := range d.Experience {
		d.Experience[i].Bullets = filled(d.Experience[i].Bullets)
	}
	for i := range d.Projects {
		d.Projects[i].Bullets = filled(d.Projects[i].Bullets)
	}
	d.Certifications, d.Achievements = filled(d.Certifications), filled(d.Achievements)
	for i := range d.Extra {
		d.Extra[i].Items = filled(d.Extra[i].Items)
	}
	if len(d.SkillGroups) == 1 && d.SkillGroups[0].Label == "" {
		d.SkillGroups = nil // a plain list
	}
}

func filled(items []string) []string {
	out := []string{}
	for _, s := range items {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}

	return out
}

// list splits "Go, React; Postgres" outside brackets.
func list(s string) []string {
	out := []string{}
	depth, from := 0, 0
	add := func(v string) {
		if v = strings.TrimLeft(strings.TrimRight(oneLine(v), " .:"), " :"); v != "" {
			out = append(out, v)
		}
	}
	for i, r := range s {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',', ';', '\n', '|', '•':
			if depth <= 0 {
				add(s[from:i])
				from = i + len(string(r))
			}
		}
	}
	add(s[from:])

	return out
}

func plain(s string) string { return strings.TrimSpace(resumedoc.Plain(s)) }

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }

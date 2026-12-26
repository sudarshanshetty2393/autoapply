package resumedoc

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// About is what a letter is about: naming these is not a claim by itself.
type About struct {
	Title   string // the job's title
	Company string
	// Years of experience the resume shows; a letter may say so even where the resume only gives dates
	Years float64
}

const (
	firstYear, lastYear = 1900, 2099 // four digits in between are a date
	nearWords           = 4          // how far around a number the words saying what it counts are looked for
	nearPercentWords    = 7
)

var (
	proseToken = regexp.MustCompile(`\d[\d,]*(?:\.\d+)?|%|\pL[\pL\pN+#/-]*`)
	startsDate = regexp.MustCompile(`^\d`)

	// "I'm applying for the … role at …": the words before or after a name that make it the job being asked about
	askingBefore = regexp.MustCompile(`(?i)\b(appl(?:y|ying|ied|ication)|interest(?:ed|s)?|excited|role|position|opening|opportunity|` +
		`join(?:ing)?|hiring|refer(?:ral|red|ring)?|team|admire|drawn|contribut(?:e|ing)|(?:to|love|like) work(?:ing)?)\b[^.;]{0,60}$`)
	askingAfter = regexp.MustCompile(`(?i)^(?:['’]s\b|\s+(?:role|position|opening|team|job|opportunity|is|are|has|builds|does)\b)`)
	firstPerson = regexp.MustCompile(`(?i)\b(?:I|my)\b`)
	// "I worked at …", "employed as a …", "I'm a …": the name as the candidate's own past or present
	employedBefore = regexp.MustCompile(`(?i)\b(?:worked|employed|served|interned|currently|previously|spent|time|tenure|career)\b` +
		`([^.;]{0,60}?)\b(?:at|for|with|as)\s+(?:an?\s+|the\s+)?$`)
	beingBefore = regexp.MustCompile(`(?i)\bI(?:['’]m| am| was|['’]ve been| have been)\s+(?:currently\s+)?(?:an?|the)\s+$`)
)

// numbers around these words say nothing about what is counted
var emptyWords = wordSet(`a an the of for in on at to by with and or from per over than more about around nearly up as is are was were
	that this it i my our we using use used daily day each every`)

// titleWords are in most software titles: a developer may call themself an engineer.
var titleWords = wordSet(`software engineer developer programmer junior`)

func wordSet(list string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(list) {
		out[wordKey(w)] = true
	}

	return out
}

// numberUse is a number with what it counts: "40% latency", "6 teams", "3 years".
type numberUse struct {
	value          string
	percent, years bool
	near           map[string]bool
}

func numberUses(line string) []numberUse {
	tokens := proseToken.FindAllString(line, -1)
	out := []numberUse{}
	for i, t := range tokens {
		if !startsDate.MatchString(t) {
			continue
		}
		u := numberUse{value: strings.ReplaceAll(t, ",", ""), near: map[string]bool{}}
		if i+1 < len(tokens) {
			next := strings.ToLower(tokens[i+1])
			u.percent = next == "%" || next == "percent"
			u.years = strings.HasPrefix(next, "year") || strings.HasPrefix(next, "yr")
		}
		reach := nearWords
		if u.percent {
			reach = nearPercentWords
		}
		for j := max(0, i-reach); j < min(len(tokens), i+reach+1); j++ {
			w := wordKey(tokens[j])
			if j != i && w != "" && w != "%" && !startsDate.MatchString(w) && !emptyWords[w] && !IsActionVerb(w) {
				u.near[w] = true
			}
		}
		out = append(out, u)
	}

	return out
}

// prose checks sentences about the candidate against the resume.
type prose struct {
	facts
	uses     []numberUse
	about    About
	mentions []mention
}

type mention struct {
	re *regexp.Regexp
	// newSkill: the name holds a skill the resume lacks ("Kubernetes Engineer", "MongoDB"), so using it can claim one
	newSkill bool
	// notTheirs: the resume doesn't have the candidate working there or as that
	notTheirs bool
}

func newProse(orig Doc, origText string, known []string, about About) prose {
	p := prose{facts: newFacts(orig, origText, known), about: about}
	for _, line := range strings.Split(orig.Text()+"\n"+origText, "\n") {
		for _, sentence := range sentences(line) {
			p.uses = append(p.uses, numberUses(sentence)...)
		}
	}
	for n := range numbersIn(origText) {
		if len(n) <= maxFactDigits { // not phone numbers or ids
			p.numbers[n] = true
		}
	}
	if whole := int(math.Round(about.Years)); whole > 0 {
		p.numbers[strconv.Itoa(whole)] = true
	}

	for i, name := range []string{about.Title, about.Company} {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		m := mention{re: regexp.MustCompile(`(?i)` + regexp.QuoteMeta(name)), notTheirs: !p.writes(name)}
		for _, s := range p.dict.Suggest(name, 0) {
			m.newSkill = m.newSkill || !p.hasSkill(s)
		}
		words := wordToken.FindAllString(name, -1)
		if i == 0 && m.notTheirs { // a title made of words the resume uses is theirs to claim
			m.notTheirs = false
			for _, w := range words {
				m.notTheirs = m.notTheirs || !p.words[wordKey(w)] && !titleWords[wordKey(w)]
			}
		}
		p.mentions = append(p.mentions, m)
	}
	// only now: the names may be written without counting as unknown ones
	for _, name := range []string{about.Title, about.Company} {
		for _, w := range wordToken.FindAllString(name, -1) {
			p.words[wordKey(w)] = true
		}
	}
	for _, w := range proseWords {
		p.words[wordKey(w)] = true
	}

	return p
}

// supported reports whether everything a sentence claims is in the resume.
func (p prose) supported(sentence string) bool {
	claim := sentence
	for _, m := range p.mentions {
		var ok bool
		if claim, ok = m.takeOut(claim); !ok {
			return false
		}
	}
	if p.unsupported(claim, p.numbers) != "" {
		return false
	}
	for _, u := range numberUses(claim) {
		if !p.counted(u) {
			return false
		}
	}

	return true
}

// takeOut replaces a name the sentence only mentions with "it", so its words aren't checked as claims. A name that is
// itself a skill stays unless the sentence is asking about the job; ok is false when it claims a past there.
func (m mention) takeOut(s string) (string, bool) {
	var b strings.Builder
	last := 0
	for _, at := range m.re.FindAllStringIndex(s, -1) {
		before, after := s[:at[0]], s[at[1]:]
		if joined(before, after) {
			continue
		}
		asking := askingAfter.MatchString(after)
		if found := askingBefore.FindStringIndex(before); found != nil && !firstPerson.MatchString(before[found[0]:]) {
			asking = true
		}
		if m.notTheirs {
			past := employedBefore.FindStringSubmatch(before)
			if beingBefore.MatchString(before) || past != nil && !askingBefore.MatchString(past[1]) {
				return s, false
			}
		}
		if m.newSkill && !asking {
			continue
		}
		b.WriteString(s[last:at[0]] + "it")
		last = at[1]
	}
	b.WriteString(s[last:])

	return b.String(), true
}

var (
	endsInWord   = regexp.MustCompile(`[\pL\pN]$`)
	startsInWord = regexp.MustCompile(`^[\pL\pN]`)
)

// joined: the name is only a part of a longer word there.
func joined(before, after string) bool {
	return endsInWord.MatchString(before) || startsInWord.MatchString(after)
}

// counted reports whether the resume has this number for the same thing: a percentage for a percentage, years for
// years, and a count of something named alike.
func (p prose) counted(u numberUse) bool {
	value, _ := strconv.ParseFloat(u.value, 64)
	if !u.percent && !u.years && len(u.value) == 4 && value >= firstYear && value <= lastYear {
		return true // a date the resume has
	}
	if u.years && value <= math.Max(math.Round(p.about.Years), p.about.Years) {
		return true
	}
	for _, r := range p.uses {
		if r.value != u.value || r.percent != u.percent || r.years != u.years {
			continue
		}
		if u.years || len(u.near) == 0 {
			return true
		}
		for w := range u.near {
			if r.near[w] {
				return true
			}
		}
	}

	return false
}

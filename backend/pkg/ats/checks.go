package ats

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// What each finding costs, in points of its area.
const (
	costUnreadable      = readableMax // a scan: nothing else matters
	costTwoColumns      = 15
	costContactInMargin = 8
	costTextInMargin    = 3
	costIcons           = 4
	costPicture         = 3

	costNoEducation    = 6
	costNoSkills       = 5
	costNoExperience   = 6
	costOddHeading     = 2 // per heading
	maxCostOddHeadings = 4
	costUndated        = 3
	costMixedDates     = 3

	costNoBullets    = 10
	costWeakBullets  = 8 // at most, scaled by the share of weak bullets
	costNoResults    = 8 // at most, scaled by the share of bullets without a result
	costLongBullets  = 3
	costLongSummary  = 2
	costFirstPerson  = 2
	costTypo         = 1 // per mistake
	maxCostTypos     = 5
	costNoEmail      = 2
	costNoPhone      = 1
	costNoLinkedIn   = 1
	costTooManyPages = 1
)

// Thresholds.
const (
	minReadableWords  = 40  // fewer words read: a scan or a picture of text
	minBulletWords    = 3   // shorter "bullets" are fragments (a skill, a date) the reading took for one
	maxBulletWords    = 35  // longer bullets are paragraphs
	maxSummaryWords   = 80  // a summary longer than this is a paragraph nobody reads
	weakShare         = 0.4 // more than this share of weak bullets is worth a finding
	noResultShare     = 0.6 // results are rarer, so the bar is higher
	maxMissingSkills  = 5   // skills named in the keyword finding
	maxIcons          = 6   // icons named in the icon finding
	maxExamples       = 2   // example bullets named in a finding
	onePageYears      = 3   // one page until about three years of experience
	twoPageYears      = 10  // two until about ten
	privateUseFirst   = 0xE000
	privateUseLast    = 0xF8FF // icon fonts draw their icons here
	minActionVerbSize = 5      // "-ed" words shorter than this ("bed", "red") aren't verbs we can trust
)

var (
	linkedinPattern  = regexp.MustCompile(`(?i)linkedin\.com/in/`)
	githubPattern    = regexp.MustCompile(`(?i)github\.com/`)
	numberPattern    = regexp.MustCompile(`\d|%|₹|\$|\bx\b`)
	firstPersonWords = regexp.MustCompile(`(?i)\b(me|my|myself)\b`)
	// a capital I on its own, not "I/O"
	firstPersonI = regexp.MustCompile(`(^|[^/\w])I([^/\w]|$)`)
	badFileName  = regexp.MustCompile(`(?i)^(document|untitled|scan|img|image|file|new|final|copy)|\(\d\)|copy of`)
)

// readable: can software read the resume as one clean flow of text?
func (c *checker) readable() {
	c.checked[Readable] = true
	l, words := c.in.Layout, len(strings.Fields(c.in.Text))

	if words < minReadableWords {
		c.add(Readable, FIX, costUnreadable, "Software can't read the text",
			"The resume looks like a scanned image or a picture of text, so an ATS sees almost nothing in it. "+
				"Export it from Word or Google Docs as a PDF instead of scanning or saving it as an image.")
		return
	}
	if l.TwoColumns {
		c.add(Readable, FIX, costTwoColumns, "Two-column layout",
			"Many ATS read straight across the page, so text from the two columns gets mixed and your sections end up "+
				"jumbled. Use a single column.")
	}
	if pdftext.HasContact(l.HeaderText) || pdftext.HasContact(l.FooterText) {
		c.add(Readable, FIX, costContactInMargin, "Contact details are in the page header or footer",
			"Many ATS skip headers and footers, so your email or phone may never be read. Put them at the top of the page body instead.")
	} else if l.HeaderText != "" || l.FooterText != "" {
		c.add(Readable, IMPROVE, costTextInMargin, "Text in the page header or footer",
			"Some ATS skip headers and footers. Keep anything important in the page body.", firstNonEmpty(l.HeaderText, l.FooterText))
	}
	if icons := iconsIn(c.in.Text); len(icons) > 0 {
		c.add(Readable, IMPROVE, costIcons, "Icons used instead of words",
			"Symbols like ✉ or ☎ come out as odd characters in an ATS. Write “Email:” and “Phone:” or just the details.", icons...)
	}
	if l.Images > 0 {
		c.add(Readable, IMPROVE, costPicture, "A photo or picture",
			"An ATS ignores pictures, and most companies hiring in India today prefer resumes without a photo. "+
				"Removing it gives your text more room.")
	}
	if c.scores[Readable] == 0 {
		c.add(Readable, GOOD, 0, "Reads cleanly as one column of text", "An ATS will read your sections in the right order.")
	}
}

// standard headings an ATS recognises, by the section they name
var sectionWords = map[string]*regexp.Regexp{
	"experience": regexp.MustCompile(`(?im)^\s*(work\s+|professional\s+)?(experience|employment|internships?|work history)\b`),
	"education":  regexp.MustCompile(`(?im)^\s*(education|academic|academics|qualifications?)\b`),
	"skills":     regexp.MustCompile(`(?im)^\s*((technical|key|core)\s+)?skills\b`),
	"projects":   regexp.MustCompile(`(?im)^\s*((academic|personal|key)\s+)?projects?\b`),
}

var standardHeading = regexp.MustCompile(`(?i)^\s*(summary|profile|professional summary|career objective|objective|` +
	`(work |professional )?experience|employment( history)?|internships?|education|academics?|(technical |key |core )?skills|` +
	`(academic |personal |key )?projects?|certifications?|achievements|awards|publications|languages|interests|` +
	`extra[- ]?curricular( activities)?|positions of responsibility|volunteering|courses|training|leadership|hobbies)\s*:?\s*$`)

// structure: standard sections an ATS looks for, labelled the way it expects, with consistent dates.
func (c *checker) structure() {
	c.checked[Structure] = true
	// the AI's list of headings when there is one (it reads two columns correctly); otherwise the text's lines
	text := c.in.Text
	if c.in.Doc != nil && len(c.in.Doc.Headings) > 0 {
		text = strings.Join(c.in.Doc.Headings, "\n")
	}
	missing := []string{}
	if !sectionWords["education"].MatchString(text) {
		missing = append(missing, "Education")
		c.scores[Structure] -= costNoEducation
	}
	if !sectionWords["skills"].MatchString(text) {
		missing = append(missing, "Skills")
		c.scores[Structure] -= costNoSkills
	}
	if !sectionWords["experience"].MatchString(text) && !sectionWords["projects"].MatchString(text) {
		missing = append(missing, "Experience or Projects")
		c.scores[Structure] -= costNoExperience
	}
	if len(missing) > 0 {
		c.findings = append(c.findings, Finding{
			Area: Structure, Level: FIX, Title: "Sections an ATS looks for are missing or unlabelled",
			Detail: "Add a section with a plain heading for each: " + strings.Join(missing, ", ") +
				". An ATS finds sections by these words.",
		})
	}

	if c.in.Doc != nil {
		odd := []string{}
		for _, h := range c.in.Doc.Headings {
			if !standardHeading.MatchString(h) {
				odd = append(odd, h)
			}
		}
		if len(odd) > 0 {
			c.add(Structure, IMPROVE, min(maxCostOddHeadings, costOddHeading*len(odd)), "Unusual section headings",
				"An ATS may not know what these sections are. Use plain names like Experience, Projects, Education, Skills.", odd...)
		}
		c.dates()
	}
	if c.scores[Structure] == 0 {
		c.add(Structure, GOOD, 0, "Standard sections, clearly labelled", "Education, skills and your experience or projects are easy to find.")
	}
}

var (
	monthYear  = regexp.MustCompile(`(?i)^(jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.?\s+\d{4}$`)
	numeric    = regexp.MustCompile(`^\d{1,2}\s*[/.-]\s*\d{2,4}$`)
	yearOnly   = regexp.MustCompile(`^\d{4}$`)
	presentish = regexp.MustCompile(`(?i)^(present|current|now|till date|ongoing)$`)
)

// dates: every role has dates, all written the same way.
func (c *checker) dates() {
	styles := map[string]bool{}
	undated := []string{}
	for _, r := range c.in.Doc.Experience {
		if strings.TrimSpace(r.Start) == "" {
			undated = append(undated, firstNonEmpty(r.Title, r.Company))
			continue
		}
		for _, d := range []string{r.Start, r.End} {
			switch d = strings.TrimSpace(d); {
			case d == "" || presentish.MatchString(d):
			case monthYear.MatchString(d):
				styles["Mon YYYY"] = true
			case numeric.MatchString(d):
				styles["MM/YYYY"] = true
			case yearOnly.MatchString(d):
				styles["YYYY"] = true
			default:
				styles["other"] = true
			}
		}
	}
	if len(undated) > 0 {
		c.add(Structure, IMPROVE, costUndated, "Roles without dates",
			"Give every job and internship a start and end date (“Jun 2023 – Present”). Recruiters and ATS use them to "+
				"count your experience.", undated...)
	}
	if len(styles) > 1 {
		c.add(Structure, IMPROVE, costMixedDates, "Dates written in different styles",
			"Write every date the same way, for example “Jun 2023 – Present”. Mixed styles can confuse how an ATS counts your experience.")
	}
}

// content: bullets that start with what you did and show the result, no long paragraphs, no first person, no typos.
func (c *checker) content() {
	if c.in.Doc == nil {
		return
	}
	c.checked[Content] = true
	doc := c.in.Doc
	bullets := doc.Bullets()

	if len(bullets) == 0 {
		c.add(Content, IMPROVE, costNoBullets, "No bullet points",
			"Describe each job and project in 2–5 short bullet points: what you did, with what, and the result.")
	} else {
		c.bullets(bullets)
	}

	if words := len(strings.Fields(doc.Summary)); words > maxSummaryWords {
		c.add(Content, IMPROVE, costLongSummary, "The summary is long",
			"Keep the summary to two or three lines about the work you want and your strongest skills.")
	}
	if all := doc.Summary + " " + strings.Join(bullets, " "); firstPersonWords.MatchString(all) || firstPersonI.MatchString(all) {
		c.add(Content, IMPROVE, costFirstPerson, "Written in the first person",
			"Leave out “I” and “my”: “Built payment APIs…”, not “I built payment APIs…”.")
	}
	if n := len(c.in.Typos); n > 0 {
		list := make([]string, 0, n)
		for _, t := range c.in.Typos {
			list = append(list, fmt.Sprintf("%s → %s", t.Wrong, t.Right))
		}
		c.add(Content, FIX, min(maxCostTypos, costTypo*n), "Spelling mistakes", "Recruiters notice spelling mistakes first. Fix these:", list...)
	}
	if c.scores[Content] == 0 {
		c.add(Content, GOOD, 0, "Strong, results-first bullets", "Your bullets start with what you did and show what changed.")
	}
}

// bullets: each starts with an action, shows a result and stays short.
func (c *checker) bullets(bullets []string) {
	weak, noResult, long := []string{}, []string{}, []string{}
	counted := 0
	for _, b := range bullets {
		words := len(strings.Fields(b))
		if words < minBulletWords {
			continue
		}
		counted++
		if !startsWithAction(b) {
			weak = append(weak, b)
		}
		if !numberPattern.MatchString(b) {
			noResult = append(noResult, b)
		}
		if words > maxBulletWords {
			long = append(long, b)
		}
	}
	if counted == 0 {
		return
	}

	if share := float64(len(weak)) / float64(counted); share > weakShare {
		c.add(Content, IMPROVE, int(math.Round(costWeakBullets*share)),
			fmt.Sprintf("%d of %d bullets don't start with what you did", len(weak), counted),
			"Start each bullet with an action word: Built, Designed, Reduced, Led, Automated. It tells the reader your part at once.",
			examples(weak)...)
	}
	if share := float64(len(noResult)) / float64(counted); share > noResultShare {
		c.add(Content, IMPROVE, int(math.Round(costNoResults*share)),
			fmt.Sprintf("%d of %d bullets show no result", len(noResult), counted),
			"Add what changed because of your work: time saved, users, speed, money, accuracy. Numbers stand out to recruiters.",
			examples(noResult)...)
	}
	if len(long) > 0 {
		c.add(Content, IMPROVE, costLongBullets, "Some bullets are too long",
			"Keep each bullet to one or two lines; split long ones.", examples(long)...)
	}
}

// keywords: the skills the user's jobs ask for most, weighted by how often, and which the resume shows.
func (c *checker) keywords() []Keyword {
	if len(c.in.Demand) == 0 {
		return []Keyword{}
	}
	c.checked[Keywords] = true

	dict := skills.Default()
	have := map[string]bool{}
	norm := make([]string, 0, len(c.in.ResumeSkills))
	for _, s := range c.in.ResumeSkills {
		norm = append(norm, dict.Normalize(s))
	}
	for _, s := range skills.WithImplied(norm) {
		have[strings.ToLower(s)] = true
	}
	// a skill written anywhere in the resume counts too
	for _, s := range dict.Suggest(c.in.Text, 0) {
		have[strings.ToLower(s)] = true
	}

	jobs := "of your matches"
	if c.in.Source == SourceSearch {
		jobs = "of jobs like the ones you search for"
	}

	out := make([]Keyword, 0, len(c.in.Demand))
	total, covered := 0.0, 0.0
	missing := []string{}
	for _, k := range c.in.Demand {
		k.Have = have[strings.ToLower(dict.Normalize(k.Skill))]
		total += k.Share
		if k.Have {
			covered += k.Share
		} else if len(missing) < maxMissingSkills {
			missing = append(missing, fmt.Sprintf("%s (%d%% %s)", k.Skill, int(math.Round(k.Share*percent)), jobs))
		}
		out = append(out, k)
	}
	if total > 0 {
		c.scores[Keywords] = -int(math.Round(keywordsMax * (1 - covered/total)))
	}
	if len(missing) > 0 {
		c.findings = append(c.findings, Finding{
			Area: Keywords, Level: IMPROVE, Title: "Skills your jobs ask for that the resume doesn't show",
			Detail: "If you have these skills, name them in your skills and in the bullet where you used them. " +
				"Only add skills you really have.",
			Examples: missing,
		})
	} else {
		c.add(Keywords, GOOD, 0, "Covers what your jobs ask for", "Your resume names the skills these jobs ask for most.")
	}

	return out
}

// basics: contact details, links, and the right length for your experience.
func (c *checker) basics() {
	c.checked[Basics] = true
	text := c.in.Text
	if !pdftext.HasEmail(text) {
		c.add(Basics, FIX, costNoEmail, "No email address", "Add a professional email address at the top, e.g. firstname.lastname@gmail.com.")
	}
	if !pdftext.HasPhone(text) {
		c.add(Basics, FIX, costNoPhone, "No phone number", "Add a phone number with the country code, e.g. +91 98765 43210.")
	}
	if !linkedinPattern.MatchString(text) {
		c.add(Basics, IMPROVE, costNoLinkedIn, "No LinkedIn link", "Add your LinkedIn profile link; most recruiters check it.")
	}
	if pages := maxPages(c.in.ExperienceYears); c.in.Layout.Pages > pages {
		c.add(Basics, IMPROVE, costTooManyPages, fmt.Sprintf("%d pages is long for your experience", c.in.Layout.Pages),
			fmt.Sprintf("Recruiters spend seconds on a first look. Aim for %d page%s.", pages, plural(pages)))
	}
	if badFileName.MatchString(strings.TrimSpace(c.in.FileName)) {
		c.add(Basics, IMPROVE, 0, "File name",
			"Name the file with your name and role, e.g. “Arjun-Mehta-Backend-Developer.pdf”; recruiters see it.", c.in.FileName)
	}
	switch {
	case c.scores[Basics] != 0:
	case githubPattern.MatchString(text):
		c.add(Basics, GOOD, 0, "Contact details and links in place", "Email, phone, LinkedIn and GitHub are easy to find.")
	default:
		c.add(Basics, GOOD, 0, "Contact details in place", "Email, phone and LinkedIn are easy to find.")
	}
}

// maxPages is the resume length that suits the experience: one page until about three years.
func maxPages(years *float64) int {
	switch {
	case years == nil || *years < onePageYears:
		return 1
	case *years < twoPageYears:
		return 2 //nolint:mnd // pages
	default:
		return 3 //nolint:mnd // pages
	}
}

var actionVerbs = map[string]bool{}

// weakOpeners say you were around, not what you did ("Worked on…", "Responsible for…")
var weakOpeners = map[string]bool{
	"worked": true, "helped": true, "responsible": true, "involved": true, "participated": true, "assisted": true,
	"was": true, "were": true, "tasked": true, "duties": true, "handled": true, "did": true, "got": true,
}

func init() {
	for _, v := range strings.Fields(`achieved added analysed analyzed architected automated boosted built
	collaborated completed configured contributed converted coordinated created cut debugged decreased defined delivered
	deployed designed developed devised directed drove eliminated enabled engineered enhanced established evaluated
	executed expanded extended facilitated fixed generated grew guided identified implemented improved increased
	initiated integrated introduced launched led maintained managed mentored migrated modelled modeled monitored optimised
	optimized organised organized owned partnered performed planned presented prototyped published raised rebuilt reduced
	refactored redesigned replaced researched resolved restructured reviewed revamped saved scaled secured set shipped
	simplified solved spearheaded standardised standardized streamlined strengthened supported taught tested trained
	transformed tuned upgraded used won wrote`) {
		actionVerbs[v] = true
	}
}

// startsWithAction: the bullet opens with a past-tense action word ("Built…", "Reduced…").
func startsWithAction(b string) bool {
	word, _, _ := strings.Cut(strings.TrimSpace(b), " ")
	first := strings.ToLower(strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }))
	if weakOpeners[first] {
		return false
	}

	return actionVerbs[first] || (len(first) >= minActionVerbSize && strings.HasSuffix(first, "ed"))
}

// iconsIn lists pictographic symbols in the text (envelopes, phones, stars, private-use icon fonts).
func iconsIn(text string) []string {
	seen := map[rune]bool{}
	out := []string{}
	for _, r := range text {
		icon := unicode.Is(unicode.So, r) || (r >= privateUseFirst && r <= privateUseLast)
		if icon && !seen[r] && r != '©' && r != '®' && r != '°' {
			seen[r] = true
			out = append(out, string(r))
		}
	}
	if len(out) > maxIcons {
		out = out[:maxIcons]
	}

	return out
}

func examples(list []string) []string {
	if len(list) > maxExamples {
		list = list[:maxExamples]
	}

	return list
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

func plural(n int) string {
	if n == 1 {
		return ""
	}

	return "s"
}

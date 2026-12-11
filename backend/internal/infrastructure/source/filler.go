package source

import (
	"regexp"
	"strings"
)

// Job descriptions carry a lot of text that says nothing about the job: the company story, benefits, equal
// opportunity statements, notices to recruitment agencies. It is stored (and sent to the AI) without them.

var (
	// fillerHeading starts a section that isn't about the job
	fillerHeading = regexp.MustCompile(`(?i)^(about (us|the company|our company|[a-z0-9&.' -]{2,40})|who we are|` +
		`our (story|mission|culture|values|commitment)|` +
		`life at\b|why (join|work)|what we offer|what('s| is) in it for you|benefits|perks|compensation (and|&) benefits|` +
		`equal (employment )?opportunit|eeo\b|diversity|inclusion|accommodation|accessibility|privacy|data protection|` +
		`to all (staffing|recruit)|recruitment agenc|agency|disclaimer|e-?verify|know your rights|additional information)`)
	// roleHeading starts a section about the job again; "About the role/team/job" is one of these
	roleHeading = regexp.MustCompile(`(?i)^(about (the|this) (role|job|team|position|opportunity)|the role|role|` +
		`job description|position|responsibilit|` +
		`what you('ll| will)? (do|bring|need|work on)|you will|you'll|requirements|qualifications|minimum|preferred|basic|` +
		`skills|experience|must|nice to have|good to have|bonus|who you are|we('re| are) looking|key|your|tech stack|location|` +
		`salary|pay|compensation range|the team|team|day to day|in this role)`)
	// fillerParagraph is a boilerplate paragraph wherever it sits
	fillerParagraph = regexp.MustCompile(`(?i)(equal opportunity employer|without regard to (race|colou?r|religion|sex)|` +
		`reasonable accommodation|e-?verify|unsolicited (resumes|applications|cvs)|recruitment agenc|staffing agenc|` +
		`does not accept (resumes|applications) from agencies|know your rights)`)
)

const (
	maxHeadingLen = 80
	// keepAtLeast: a description that would lose more than this share is left alone (an unusual layout)
	keepAtLeast = 0.3
	minKept     = 300
)

// StripFiller removes the sections and paragraphs of a job description that aren't about the job.
func StripFiller(text string) string {
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	skipping := false

	for _, line := range lines {
		t := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "•*-#"))
		if isHeading(t) {
			switch {
			case roleHeading.MatchString(t):
				skipping = false
			case fillerHeading.MatchString(t):
				skipping = true
				continue
			}
		}
		if skipping || fillerParagraph.MatchString(t) {
			continue
		}
		kept = append(kept, line)
	}

	out := CleanText(strings.Join(kept, "\n"))
	if len(out) < minKept || float64(len(out)) < keepAtLeast*float64(len(text)) {
		return text
	}

	return out
}

// isHeading: a short line that isn't a sentence ("Benefits", "About us:", "WHAT WE OFFER").
func isHeading(t string) bool {
	if t == "" || len(t) > maxHeadingLen {
		return false
	}
	t = strings.TrimRight(t, ": ")
	return !strings.HasSuffix(t, ".") && len(strings.Fields(t)) <= 8
}

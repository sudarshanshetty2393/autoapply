package llm

import (
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	maxHeadingLength = 80
	midMaxYears      = 4
)

var (
	titleRoles = []struct {
		role    string
		pattern *regexp.Regexp
	}{
		{RoleFullStack, regexp.MustCompile(`(?i)full[\s-]?stack`)},
		{RoleMobile, regexp.MustCompile(`(?i)\b(android|ios|mobile|flutter|react native)\b`)},
		{RoleFrontend, regexp.MustCompile(`(?i)\b(front[\s-]?end|ui engineer|web engineer)\b`)},
		{RoleML, regexp.MustCompile(`(?i)\b(machine learning|ml|ai engineer|data scientist|applied scientist)\b`)},
		{RoleData, regexp.MustCompile(`(?i)\b(data engineer|analytics engineer|data platform|big data)\b`)},
		{RoleDevOps, regexp.MustCompile(`(?i)\b(devops|sre|site reliability|platform engineer|infrastructure|cloud engineer)\b`)},
		{RoleQA, regexp.MustCompile(`(?i)\b(qa|sdet|quality|test engineer|automation engineer)\b`)},
		{RoleBackend, regexp.MustCompile(`(?i)\b(back[\s-]?end|server[\s-]side|api engineer|distributed systems)\b`)},
	}

	categoryRoles = map[string]string{
		"Backend": RoleBackend, "Database": RoleBackend, "Messaging": RoleBackend,
		"Frontend": RoleFrontend, "Mobile": RoleMobile, "Data": RoleData, "DevOps": RoleDevOps,
		"Cloud": RoleDevOps, "ML": RoleML, "Testing": RoleQA,
	}

	seniorityPatterns = []struct {
		level   string
		pattern *regexp.Regexp
	}{
		{SeniorityIntern, regexp.MustCompile(`(?i)\b(intern|internship|trainee)\b`)},
		{SeniorityManager, regexp.MustCompile(`(?i)\b(manager|head of|director|vp)\b`)},
		{SeniorityStaff, regexp.MustCompile(`(?i)\b(staff|principal|architect|lead)\b`)},
		{SenioritySenior, regexp.MustCompile(`(?i)\b(senior|sr\.?|iii|3)\b`)},
		{SeniorityJunior, regexp.MustCompile(`(?i)\b(junior|jr\.?|associate|graduate|entry|new grad|i|1)\b`)},
		{SeniorityMid, regexp.MustCompile(`(?i)\b(ii|2|sde-?2)\b`)},
	}

	niceHeading = regexp.MustCompile(`(?i)(nice[\s-]to[\s-]have|bonus|preferred|good to have|plus\b|would be great)`)
	mustHeading = regexp.MustCompile(`(?i)(requirement|qualification|must[\s-]have|you have|what you.?ll need|` +
		`what we.?re looking for|skills|about you|you bring)`)
)

// KeywordAnalyze reads a JD without an LLM, using the skills dictionary and
// heading cues. It is the fallback when no provider key is configured.
func KeywordAnalyze(title string, jd string, maxSkills int) JDAnalysis {
	dict := skills.Default()
	must, nice := splitSkills(jd, maxSkills)

	analysis := JDAnalysis{
		RoleCategory:     roleFromTitle(title, append(append([]string{}, must...), nice...), dict),
		MustHaveSkills:   must,
		NiceToHaveSkills: nice,
		Seniority:        seniorityFromTitle(title),
		Provider:         ProviderKeyword,
		Model:            ProviderKeyword,
	}

	analysis.ExperienceMinYears, analysis.ExperienceMaxYears = ParseExperience(jd)

	if analysis.Seniority == SeniorityUnknown && analysis.ExperienceMinYears != nil {
		analysis.Seniority = seniorityFromYears(*analysis.ExperienceMinYears)
	}

	return analysis
}

// splitSkills puts skills found under "nice to have" style headings into nice, the rest into must.
func splitSkills(jd string, maxSkills int) ([]string, []string) {
	dict := skills.Default()
	var mustText, niceText strings.Builder
	inNice := false

	for _, line := range strings.Split(jd, "\n") {
		trimmed := strings.TrimSpace(line)
		isHeading := len(trimmed) < maxHeadingLength && !strings.HasPrefix(trimmed, "•")

		switch {
		case isHeading && niceHeading.MatchString(trimmed):
			inNice = true
		case isHeading && mustHeading.MatchString(trimmed):
			inNice = false
		}

		if inNice {
			niceText.WriteString(line + "\n")
		} else {
			mustText.WriteString(line + "\n")
		}
	}

	must := dict.Suggest(mustText.String(), maxSkills)
	inMust := map[string]bool{}
	for _, s := range must {
		inMust[s] = true
	}

	nice := []string{}
	for _, s := range dict.Suggest(niceText.String(), maxSkills) {
		if !inMust[s] {
			nice = append(nice, s)
		}
	}

	return must, nice
}

func roleFromTitle(title string, found []string, dict *skills.Dictionary) string {
	for _, r := range titleRoles {
		if r.pattern.MatchString(title) {
			return r.role
		}
	}

	counts := map[string]int{}
	for _, s := range found {
		if role, ok := categoryRoles[dict.CategoryOf(s)]; ok {
			counts[role]++
		}
	}

	best, bestCount := RoleOther, 0
	for _, role := range RoleCategories {
		if counts[role] > bestCount {
			best, bestCount = role, counts[role]
		}
	}

	if counts[RoleBackend] > 0 && counts[RoleFrontend] > 0 && counts[RoleFrontend]*2 >= counts[RoleBackend] {
		return RoleFullStack
	}

	return best
}

func seniorityFromTitle(title string) string {
	for _, s := range seniorityPatterns {
		if s.pattern.MatchString(title) {
			return s.level
		}
	}

	return SeniorityUnknown
}

func seniorityFromYears(years int) string {
	switch {
	case years <= 1:
		return SeniorityJunior
	case years <= midMaxYears:
		return SeniorityMid
	default:
		return SenioritySenior
	}
}

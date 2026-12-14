package jobtitle

import (
	"regexp"
	"strings"
)

var (
	nonWord = regexp.MustCompile(`[^a-z0-9+#&]+`)

	// "Manager" names the job, not a level above it, in these titles ("Product Manager" is a product role that
	// freshers can be hired into as an APM). Only "Senior …", "Head", "Director" and the like make them senior.
	managerRoles = regexp.MustCompile(`\b(product|project|program|programme|account|accounts|relationship|territory|` +
		`category|store|office|branch|area|community|content|marketing|brand|campaign|social media|event|events|` +
		`customer success|success|partner|partnerships|channel|key account|sales|business development|operations|` +
		`property|facility|facilities|case|care|delivery|release|scrum|hr|talent|payroll|procurement|purchase|` +
		`inventory|warehouse|logistics|fleet|shift|floor|restaurant|front office|guest relations|merchandise|` +
		`credit|loan|insurance|wealth|compliance|risk|audit|tax|finance|treasury) manager\b`)

	// in Indian companies these are early management grades, a few years into a career
	juniorManager = regexp.MustCompile(`\b(assistant|asst|deputy|associate) manager\b`)

	// checked in this order, the first that matches is the level; a title still holding "manager" after the
	// replacements above is MANAGER
	levelPatterns = []struct {
		level   Level
		pattern *regexp.Regexp
	}{
		{MANAGER, regexp.MustCompile(`\b(director|vp|vice president|svp|evp|cto|ceo|cfo|coo|cio|ciso|chief|head of|head|` +
			`general manager|gm|engineering manager|manager of engineering|manager engineering|development manager|` +
			`senior manager|sr manager|associate director|group manager|country manager|regional manager)\b`)},
		{STAFF, regexp.MustCompile(`\b(principal|staff|distinguished|fellow|architect|lead|leader|team lead|tech lead|` +
			`technical lead)\b`)},
		{SENIOR, regexp.MustCompile(`\b(senior|sr|snr|sde 3|sde iii|sde3)\b`)},
		{INTERN, regexp.MustCompile(`\b(intern|interns|internship|co op|coop|apprentice|apprenticeship|summer analyst|` +
			`summer associate|working student|student)\b`)},
		{MID, regexp.MustCompile(`\b(sde 2|sde ii|sde2|mid level|mid|intermediate)\b`)},
		{JUNIOR, regexp.MustCompile(`\b(junior|jr|entry level|entry|graduate|grad|new grad|fresher|freshers|trainee|` +
			`early career|university|campus|sde 1|sde i|sde1|associate)\b`)},
	}

	// a role noun followed by a level number: "Engineer II", "Developer 3", "Analyst I"
	numberedLevel = regexp.MustCompile(`\b(engineer|developer|analyst|scientist|designer|consultant|specialist|` +
		`associate|administrator|architect|programmer|technician|representative|executive|officer|writer|sde|swe|` +
		`mts|member of technical staff)\s+(i|ii|iii|iv|v|1|2|3|4|5)\b`)

	numberLevels = map[string]Level{
		"i": JUNIOR, "1": JUNIOR, "ii": MID, "2": MID, "iii": SENIOR, "3": SENIOR,
		"iv": STAFF, "4": STAFF, "v": STAFF, "5": STAFF,
	}
)

// LevelOf reads a title's seniority. A title with no level word is UNKNOWN: its experience requirement decides.
func LevelOf(title string) Level {
	t := normalize(title)
	// a title, not a level: "Staff" here isn't a staff engineer
	t = strings.ReplaceAll(t, "member of technical staff", "mts")

	// "Manager" that names the job ("Product Manager") or a junior management grade is not a management level
	t = managerRoles.ReplaceAllStringFunc(t, func(m string) string { return strings.TrimSuffix(m, " manager") + " role" })
	t = juniorManager.ReplaceAllString(t, "mid role")
	// "Lead Generation", "lead to cash": not a lead role
	t = strings.NewReplacer("lead generation", "", "lead gen", "", "lead to cash", "").Replace(t)

	for _, p := range levelPatterns {
		if p.pattern.MatchString(t) {
			return p.level
		}
		if p.level == INTERN {
			// after the senior and intern words, a numbered level beats "associate" or "graduate"
			// ("Associate Engineer II" is MID)
			if m := numberedLevel.FindStringSubmatch(t); m != nil {
				return numberLevels[m[2]]
			}
		}
	}
	if strings.Contains(t, "manager") {
		return MANAGER
	}

	return UNKNOWN
}

// normalize lowercases a title and turns punctuation into spaces: "SDE-II (Backend)" → "sde ii backend",
// "Sr. Engineer" → "sr engineer", "Co-op" → "co op".
func normalize(title string) string {
	return strings.Join(strings.Fields(nonWord.ReplaceAllString(strings.ToLower(title), " ")), " ")
}

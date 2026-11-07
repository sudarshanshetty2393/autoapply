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
	// titleRoles are checked in order: specific kinds of work before the broad ones they overlap (ERP and solutions
	// before backend and sales, hardware and mechanical before design, banking and consulting before analysts).
	// A title none of them names, or one stopped by the software entry (role ""), is judged by its skills.
	titleRoles = []struct {
		role    string
		pattern *regexp.Regexp
	}{
		{RoleFullStack, regexp.MustCompile(`(?i)full[\s-]?stack|\b(mern|mean) stack`)},
		{RoleERPCRM, regexp.MustCompile(`(?i)\b(sap|abap|salesforce|servicenow|netsuite|dynamics 365|oracle (apps|ebs|fusion|erp)|` +
			`workday (consultant|analyst|integration)|erp)\b`)},
		{RoleSolutions, regexp.MustCompile(`(?i)\b(solutions? (engineer|architect|consultant)|sales engineer|pre-?sales|` +
			`implementation (consultant|engineer|specialist)|technical consultant|customer engineer|technical account manager|` +
			`forward deployed)\b`)},
		{RoleGameDev, regexp.MustCompile(`(?i)\b(game|games|gameplay|unity|unreal)\b`)},
		{RoleEmbedded, regexp.MustCompile(`(?i)\b(embedded|firmware|iot|bsp|kernel|device drivers?|autosar)\b`)},
		{RoleHardware, regexp.MustCompile(`(?i)\b(vlsi|asic|fpga|rtl|physical design|design verification|dft|analog design|` +
			`pcb|hardware (engineer|design)|silicon|chip design|electronics engineer)\b`)},
		{RoleMobile, regexp.MustCompile(`(?i)\b(android|ios|mobile|flutter|react native)\b`)},
		{RoleFrontend, regexp.MustCompile(`(?i)\b(front[\s-]?end|ui engineer|ui developer|web engineer|web developer|` +
			`react developer|angular developer|javascript developer)\b`)},
		{RoleML, regexp.MustCompile(`(?i)\b(machine learning|ml|ai engineer|data scientist|applied scientist)\b`)},
		{RoleData, regexp.MustCompile(`(?i)\b(data engineer|analytics engineer|data platform|big data|etl|sql developer)\b`)},
		{RoleSecurity, regexp.MustCompile(`(?i)\b(security|appsec|infosec|penetration|soc analyst|cyber)\b`)},
		{RoleNetworking, regexp.MustCompile(`(?i)\b(network (engineer|administrator|architect)|networking|telecom|rf engineer|` +
			`noc|voip|ccna|ran)\b`)},
		{RoleDevOps, regexp.MustCompile(`(?i)\b(devops|sre|site reliability|platform engineer|infrastructure|cloud engineer)\b`)},
		{RoleITSupport, regexp.MustCompile(`(?i)\b(it support|desktop support|systems? administrator|sysadmin|help ?desk|` +
			`service desk|database administrator|dba|it administrator|(linux|windows) administrator|it technician)\b`)},
		{RoleQA, regexp.MustCompile(`(?i)\b(qa|sdet|quality assurance|quality engineer|test engineer|automation engineer)\b`)},
		{RoleBackend, regexp.MustCompile(`(?i)\b(back[\s-]?end|server[\s-]side|api engineer|distributed systems)\b`)},
		// a software title not placed above is judged by its skills, so a domain word in it ("Software Engineer,
		// Insurance", "Python Developer - Travel") doesn't make it a business job
		{"", regexp.MustCompile(`(?i)\b(software|programmers?|sde|member of technical staff)\b|` +
			`\b(java|python|golang|node\.?js|php|ruby|scala|kotlin|rust)\s+developer\b|\.net developer`)},
		{RoleElectrical, regexp.MustCompile(`(?i)\b(electrical|power systems|instrumentation|substation|switchgear|solar|plc|` +
			`scada|control systems)\b`)},
		{RoleMechanical, regexp.MustCompile(`(?i)\b(mechanical|automotive engineer|hvac|cad engineer|aerospace|piping|` +
			`thermal engineer|cae)\b`)},
		{RoleCivil, regexp.MustCompile(`(?i)\b(civil|construction|structural|site engineer|quantity surveyor|surveyor|bim)\b`)},
		{RoleChemical, regexp.MustCompile(`(?i)\b(chemical engineer|process engineer|petroleum|environmental engineer|ehs|hse|` +
			`safety (officer|engineer))\b`)},
		{RoleMfg, regexp.MustCompile(`(?i)\b(production (engineer|supervisor)|manufacturing|plant engineer|industrial engineer|` +
			`quality control|qc inspector|six sigma)\b`)},
		{RolePharma, regexp.MustCompile(`(?i)\b(clinical (research|data|trial)|pharmacovigilance|drug safety|regulatory affairs|` +
			`medical (writer|representative)|biotech\w*|microbiolog\w*|pharma|pharmaceutical)\b`)},
		{RoleHealthcare, regexp.MustCompile(`(?i)\b(nurse|nursing|doctor|physician|medical officer|physiotherapist|pharmacist|` +
			`dentist|dietitian|medical cod(er|ing)|lab technician|radiographer|surgeon|mbbs|healthcare)\b`)},
		{RoleScience, regexp.MustCompile(`(?i)\b(scientist|research (associate|assistant)|chemist|physicist|biologist)\b`)},
		{RoleField, regexp.MustCompile(`(?i)\b(field service|field engineer|service engineer|installation|technician|electrician|` +
			`maintenance engineer)\b`)},
		{RoleProduct, regexp.MustCompile(`(?i)\b(product manager|product owner|product lead|head of product|apm|product management)\b`)},
		{RoleEducation, regexp.MustCompile(`(?i)\b(teacher|tutor|lecturer|professor|faculty|trainer|instructional design\w*|` +
			`academic|teaching|educator|curriculum)\b`)},
		{RoleMedia, regexp.MustCompile(`(?i)\b(video|motion graphics|animator|animation|photographer|photography|3d artist|vfx|` +
			`sound engineer)\b`)},
		{RoleContent, regexp.MustCompile(`(?i)\b(content (writer|editor|strategist)|copywriter|technical writer|writer|journalist|` +
			`proofreader|editor)\b`)},
		{RoleDesign, regexp.MustCompile(`(?i)\b(designer|ux|ui/ux|user research|design lead|creative)\b`)},
		{RoleBanking, regexp.MustCompile(`(?i)\b(credit|underwrit\w*|loans?|investment bank\w*|wealth|insurance|kyc|aml|` +
			`risk analyst|equity research|claims)\b`)},
		{RoleConsulting, regexp.MustCompile(`(?i)\b((management|strategy|business|associate|functional|process) consultant|` +
			`consulting|strategy analyst)\b`)},
		{RoleAnalytics, regexp.MustCompile(`(?i)\b(analyst|analytics|business intelligence|bi developer|insights|mis)\b`)},
		{RoleSales, regexp.MustCompile(`(?i)\b(sales|account executive|business development|bdr|sdr|account manager|inside sales)\b`)},
		{RoleMarketing, regexp.MustCompile(`(?i)\b(marketing|seo|sem|content|growth|brand|social media|communications|pr manager)\b`)},
		{RoleHospitality, regexp.MustCompile(`(?i)\b(hotel|chef|cook|travel|tourism|guest relations|front office|restaurant|` +
			`food and beverage|f&b|cabin crew|event manager|housekeeping|hospitality)\b`)},
		{RoleRetail, regexp.MustCompile(`(?i)\b(store manager|retail|merchandiser|merchandising|cashier|category manager|` +
			`floor manager|showroom)\b`)},
		{RoleAdmin, regexp.MustCompile(`(?i)\b(administrative|admin executive|office (administrator|manager)|executive assistant|` +
			`personal assistant|receptionist|front desk|data entry|back office|facilities)\b`)},
		{RoleSupport, regexp.MustCompile(`(?i)\b(customer success|customer support|customer experience|customer service|support|` +
			`call cent(er|re))\b`)},
		{RoleFinance, regexp.MustCompile(`(?i)\b(finance|financial|accountant|accounting|accounts|audit|auditor|tax|treasury|` +
			`controller|fp&a|payable|receivable)\b`)},
		{RoleHR, regexp.MustCompile(`(?i)\b(hr|hrbp|human resources|recruiter|recruiting|recruitment|talent acquisition|` +
			`people partner|payroll)\b`)},
		{RoleLegal, regexp.MustCompile(`(?i)\b(legal|counsel|lawyer|attorney|paralegal|compliance|company secretary)\b`)},
		{RoleOperations, regexp.MustCompile(`(?i)\b(operations|supply chain|logistics|procurement|program manager|` +
			`project manager|business operations|strategy)\b`)},
	}

	categoryRoles = map[string]string{
		"Backend": RoleBackend, "Database": RoleBackend, "Messaging": RoleBackend,
		"Frontend": RoleFrontend, "Mobile": RoleMobile, "Data": RoleData, "DevOps": RoleDevOps,
		"Cloud": RoleDevOps, "ML": RoleML, "Testing": RoleQA, "Security": RoleSecurity,
		"Product": RoleProduct, "Analytics": RoleAnalytics, "Design": RoleDesign, "Sales": RoleSales,
		"Marketing": RoleMarketing, "Support": RoleSupport, "Operations": RoleOperations,
		"Finance": RoleFinance, "HR": RoleHR, "Legal": RoleLegal,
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
			if r.role == "" {
				break
			}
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

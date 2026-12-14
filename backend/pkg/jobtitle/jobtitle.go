// Package jobtitle reads a job title: the kinds of work it names (job categories) and its seniority.
// The title reader runs before the AI reads a job, so it decides cheaply which jobs are worth reading at all:
// it may name several kinds ("Sales Engineer" is solutions and sales), and a generic software title ("Software
// Engineer", "SDE II") names none, leaving the AI to judge the kind by the job's duties.
package jobtitle

import (
	"regexp"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
)

// Level is a title's seniority, in the job reader's own terms (llm.Seniority*).
type Level string

const (
	INTERN  Level = "INTERN"
	JUNIOR  Level = "JUNIOR"
	MID     Level = "MID"
	SENIOR  Level = "SENIOR"
	STAFF   Level = "STAFF"
	MANAGER Level = "MANAGER"
	UNKNOWN Level = "UNKNOWN"
)

// Title is what a job title says.
type Title struct {
	Kinds    []jobcategoryenum.JobCategory // kinds of work the title names, in pattern order; empty when it names none
	Software bool                          // a generic software title: some software kind, decided by the job's duties
	Level    Level
}

// software marks the generic software entry in kindPatterns: a title it matches is a software job whatever domain
// word follows ("Software Engineer, Insurance", "Python Developer - Travel"), so later (business) kinds don't apply.
const software jobcategoryenum.JobCategory = ""

type kindPattern struct {
	kind    jobcategoryenum.JobCategory
	pattern *regexp.Regexp
}

// kindPatterns are checked in order: specific kinds of work before the broad ones they overlap (ERP and solutions
// before backend and sales, hardware and mechanical before design, banking and consulting before analysts).
var (
	kindPatterns = []kindPattern{
		{jobcategoryenum.FULL_STACK, regexp.MustCompile(`(?i)full[\s-]?stack|\b(mern|mean) stack`)},
		{jobcategoryenum.ERP_CRM, regexp.MustCompile(`(?i)\b(sap|abap|salesforce|servicenow|netsuite|dynamics 365|oracle (apps|ebs|` +
			`fusion|erp)|` +
			`workday (consultant|analyst|integration)|erp)\b`)},
		{jobcategoryenum.SOLUTIONS, regexp.MustCompile(`(?i)\b(professional services|solutions? architecture|value engineer|` +
			`enterprise architect|` +
			`ai architect|developer advocate|developer relations|devrel|solutions? (engineer|architect|` +
			`consultant)|sales engineer|pre-?sales|` +
			`implementation (consultant|engineer|specialist)|technical consultant|customer engineer|technical account manager|` +
			`forward deployed)\b`)},
		{jobcategoryenum.GAME_DEV, regexp.MustCompile(`(?i)\b(game|games|gameplay|unity|unreal)\b`)},
		{jobcategoryenum.EMBEDDED, regexp.MustCompile(`(?i)\b(embedded|firmware|iot|bsp|kernel|device drivers?|autosar)\b`)},
		{jobcategoryenum.HARDWARE, regexp.MustCompile(`(?i)\b(vlsi|asic|fpga|rtl|physical design|design verification|dft|analog design|` +
			`pcb|hardware (engineer|design)|silicon|chip design|electronics engineer)\b`)},
		{jobcategoryenum.MOBILE, regexp.MustCompile(`(?i)\b(android|ios|mobile|flutter|react native)\b`)},
		{jobcategoryenum.FRONTEND, regexp.MustCompile(`(?i)\b(front[\s-]?end|ui engineer|ui developer|web engineer|web developer|` +
			`react developer|angular developer|javascript developer)\b`)},
		{jobcategoryenum.ML, regexp.MustCompile(`(?i)\b(machine learning|ml|ai engineer|data scientist|applied scientist)\b`)},
		{jobcategoryenum.DATA, regexp.MustCompile(`(?i)\b(data engineer|analytics engineer|data platform|big data|etl|sql developer)\b`)},
		{jobcategoryenum.SECURITY, regexp.MustCompile(`(?i)\b(security|appsec|infosec|penetration|soc analyst|cyber)\b`)},
		{jobcategoryenum.NETWORKING, regexp.MustCompile(`(?i)\b(network (engineer|administrator|architect)|networking|telecom|rf engineer|` +
			`noc|voip|ccna|ran)\b`)},
		{jobcategoryenum.DEVOPS, regexp.MustCompile(`(?i)\b(reliability engineer|devops|sre|site reliability|platform engineer|` +
			`infrastructure|` +
			`cloud engineer)\b`)},
		{jobcategoryenum.IT_SUPPORT, regexp.MustCompile(`(?i)\b(it support|desktop support|systems? administrator|sysadmin|help ?desk|` +
			`service desk|database administrator|dba|it administrator|(linux|windows) administrator|it technician)\b`)},
		{jobcategoryenum.QA, regexp.MustCompile(`(?i)\b(qa|sdet|quality assurance|quality engineer|test engineer|automation engineer)\b`)},
		{jobcategoryenum.BACKEND, regexp.MustCompile(`(?i)\b(back[\s-]?end|server[\s-]side|api engineer|distributed systems)\b`)},
		// a software title not placed above is judged by its skills, so a domain word in it ("Software Engineer,
		// Insurance", "Python Developer - Travel") doesn't make it a business job
		{software, regexp.MustCompile(`(?i)\b(software|programmers?|sde|swe|member of technical staff|(staff|principal|founding|` +
			`senior) engineer|engineering manager|manager,? engineering)\b|` +
			`\b(java|python|golang|node\.?js|php|ruby|scala|kotlin|rust)\s+developer\b|\.net developer`)},
		{jobcategoryenum.ELECTRICAL, regexp.MustCompile(`(?i)\b(electrical|power systems|instrumentation|substation|switchgear|solar|plc|` +
			`scada|control systems)\b`)},
		{jobcategoryenum.MECHANICAL, regexp.MustCompile(`(?i)\b(mechanical|automotive engineer|hvac|cad engineer|aerospace|piping|` +
			`thermal engineer|cae)\b`)},
		{jobcategoryenum.CIVIL, regexp.MustCompile(`(?i)\b(civil|construction|structural|site engineer|quantity surveyor|surveyor|bim)\b`)},
		{jobcategoryenum.CHEMICAL, regexp.MustCompile(`(?i)\b(chemical engineer|process engineer|petroleum|environmental engineer|ehs|hse|` +
			`safety (officer|engineer))\b`)},
		{jobcategoryenum.MANUFACTURING, regexp.MustCompile(`(?i)\b(production (engineer|supervisor)|manufacturing|plant engineer|` +
			`industrial engineer|` +
			`quality control|qc inspector|six sigma)\b`)},
		{jobcategoryenum.PHARMA, regexp.MustCompile(`(?i)\b(clinical (research|data|trial)|pharmacovigilance|drug safety|` +
			`regulatory affairs|` +
			`medical (writer|representative)|biotech\w*|microbiolog\w*|pharma|pharmaceutical)\b`)},
		{jobcategoryenum.HEALTHCARE, regexp.MustCompile(`(?i)\b(nurse|nursing|doctor|physician|medical officer|physiotherapist|pharmacist|` +
			`dentist|dietitian|medical cod(er|ing)|lab technician|radiographer|surgeon|mbbs|healthcare)\b`)},
		{jobcategoryenum.SCIENCE, regexp.MustCompile(`(?i)\b(scientist|research (associate|assistant)|chemist|physicist|biologist)\b`)},
		{jobcategoryenum.FIELD_SERVICE, regexp.MustCompile(`(?i)\b(field service|field engineer|service engineer|installation|technician|` +
			`electrician|` +
			`maintenance engineer)\b`)},
		{jobcategoryenum.PRODUCT, regexp.MustCompile(`(?i)\b(product manager|product owner|product lead|head of product|apm|` +
			`product management)\b`)},
		{jobcategoryenum.EDUCATION, regexp.MustCompile(`(?i)\b(teacher|tutor|lecturer|professor|faculty|trainer|instructional design\w*|` +
			`academic|teaching|educator|curriculum)\b`)},
		{jobcategoryenum.MEDIA, regexp.MustCompile(`(?i)\b(video|motion graphics|animator|animation|photographer|photography|3d artist|vfx|` +
			`sound engineer)\b`)},
		{jobcategoryenum.CONTENT, regexp.MustCompile(`(?i)\b(content (writer|editor|strategist)|copywriter|technical writer|writer|` +
			`journalist|` +
			`proofreader|editor)\b`)},
		{jobcategoryenum.DESIGN, regexp.MustCompile(`(?i)\b(designer|ux|ui/ux|user research|design lead|creative)\b`)},
		{jobcategoryenum.BANKING, regexp.MustCompile(`(?i)\b(risk (specialist|manager|associate)|fraud|credit|underwrit\w*|loans?|` +
			`investment bank\w*|` +
			`wealth|insurance|kyc|aml|` +
			`risk analyst|equity research|claims)\b`)},
		{jobcategoryenum.CONSULTING, regexp.MustCompile(`(?i)\b((management|strategy|business|associate|functional|process) consultant|` +
			`consulting|strategy analyst)\b`)},
		{jobcategoryenum.ANALYTICS, regexp.MustCompile(`(?i)\b(analyst|analytics|business intelligence|bi developer|insights|mis)\b`)},
		{jobcategoryenum.SALES, regexp.MustCompile(`(?i)\b(account (engineer|partner|director|development|representative)|sales|` +
			`account executive|` +
			`business development|bdr|sdr|account manager|inside sales)\b`)},
		{jobcategoryenum.MARKETING, regexp.MustCompile(`(?i)\b(marketing|seo|sem|content|growth|brand|social media|communications|` +
			`pr manager)\b`)},
		{jobcategoryenum.HOSPITALITY, regexp.MustCompile(`(?i)\b(hotel|chef|cook|travel|tourism|guest relations|front office|restaurant|` +
			`food and beverage|f&b|cabin crew|event manager|housekeeping|hospitality)\b`)},
		{jobcategoryenum.RETAIL, regexp.MustCompile(`(?i)\b(store manager|retail|merchandiser|merchandising|cashier|category manager|` +
			`floor manager|showroom)\b`)},
		{jobcategoryenum.ADMIN, regexp.MustCompile(`(?i)\b(administrative|admin executive|office (administrator|manager)|` +
			`executive assistant|` +
			`personal assistant|receptionist|front desk|data entry|back office|facilities)\b`)},
		{jobcategoryenum.SUPPORT, regexp.MustCompile(`(?i)\b(customer success|customer support|customer experience|customer service|` +
			`support|` +
			`call cent(er|re))\b`)},
		{jobcategoryenum.FINANCE, regexp.MustCompile(`(?i)\b(finance|financial|accountant|accounting|accounts|audit|auditor|tax|treasury|` +
			`controller|fp&a|payable|receivable)\b`)},
		{jobcategoryenum.HR, regexp.MustCompile(`(?i)\b(sourcer|sourcing specialist|ta services|hr|hrbp|human resources|recruiter|` +
			`recruiting|recruitment|talent acquisition|` +
			`people partner|payroll)\b`)},
		{jobcategoryenum.LEGAL, regexp.MustCompile(`(?i)\b(legal|counsel|lawyer|attorney|paralegal|compliance|company secretary)\b`)},
		{jobcategoryenum.OPERATIONS, regexp.MustCompile(`(?i)\b(pmo|process improvement|program management|transportation|` +
			`deployment strategist|dispatch|operations|supply chain|` +
			`logistics|procurement|` +
			`program manager|` +
			`project manager|business operations|strategy)\b`)},
	}
)

// Read reads a title's kinds of work and seniority.
func Read(title string) Title {
	t := Title{Level: LevelOf(title)}
	// "Assistant Manager_HRBP": an underscore joins words for \b, so read it as a space
	title = strings.ReplaceAll(title, "_", " ")
	for _, k := range kindPatterns {
		if !k.pattern.MatchString(title) {
			continue
		}
		if k.kind == software {
			t.Software = true
			break
		}
		t.Kinds = append(t.Kinds, k.kind)
	}

	return t
}

// FirstKind is the first kind the title names, as the keyword job reader uses it; ok is false for a generic software
// title or one that names no kind (both are then judged by the job's skills).
func FirstKind(title string) (jobcategoryenum.JobCategory, bool) {
	t := Read(title)
	if len(t.Kinds) == 0 {
		return "", false
	}

	return t.Kinds[0], true
}

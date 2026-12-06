package llm

import "strings"

const analyzeSystemPrompt = `You read job descriptions of any kind (software, engineering, data, business, creative,
healthcare, education, services and more) and extract facts for a job-matching tool.
Return only what the description states or clearly implies. Do not invent requirements.

roleCategory: the main kind of work, judged by what the person will do day to day.
  Software & IT: BACKEND, FRONTEND, FULL_STACK (only when both backend and frontend work are required), MOBILE,
  DEVOPS (also SRE, cloud, platform, infrastructure), QA (testing, SDET), SECURITY (cybersecurity), EMBEDDED
  (embedded software, firmware, IoT), GAME_DEV (game development), IT_SUPPORT (IT support, helpdesk, system and
  database administration), NETWORKING (network and telecom engineering), ERP_CRM (SAP, Salesforce, ServiceNow,
  Oracle Apps and other ERP or CRM work).
  Data & AI: DATA (data engineering), ML (also AI and data science), ANALYTICS (data, business and BI analysts).
  Core engineering: HARDWARE (electronics, VLSI and chip design, PCB, hardware engineering), ELECTRICAL (electrical,
  power, instrumentation and control), MECHANICAL (also automotive and aerospace design), CIVIL (also construction,
  structural, surveying, architecture), CHEMICAL (chemical, process, environmental and safety engineering),
  MANUFACTURING (production, plant, industrial and quality engineering in manufacturing), FIELD_SERVICE (field
  service and installation engineers, technicians).
  Business: PRODUCT (product management), SALES (also business development and account management), SOLUTIONS
  (solutions, sales and pre-sales engineering, implementation and technical consulting), MARKETING (also growth,
  SEO, brand), SUPPORT (customer success, customer service and support), OPERATIONS (also supply chain,
  procurement, logistics, project and program management), FINANCE (accounting, audit, tax, FP&A), BANKING
  (banking, credit, risk, investment, insurance, wealth), HR (also recruiting, payroll), LEGAL (also compliance),
  CONSULTING (management and strategy consulting), ADMIN (administration, office and executive assistants, data
  entry, back office).
  Creative & media: DESIGN (UX, UI, product and graphic design), CONTENT (writing, copywriting, editing, technical
  writing, journalism), MEDIA (video, animation, photography, audio and other production).
  Healthcare & science: HEALTHCARE (doctors, nurses, therapists, pharmacists, lab and medical staff), PHARMA
  (pharma, biotech, clinical research, regulatory, drug safety), SCIENCE (scientific research and lab science).
  Education & services: EDUCATION (teaching, tutoring, training, instructional design), HOSPITALITY (hotels,
  travel, food and events), RETAIL (stores, merchandising, category management).
  OTHER only when none fits.
mustHaveSkills: every skill the description requires: in requirement sections ("requirements", "must have", "you
  have", "qualifications", "what we're looking for") and skills the responsibilities clearly depend on. Read the
  whole description, including lists like "Java/Spring/Hibernate" and "experience with X or Y" (list both).
niceToHaveSkills: skills described as a plus, preferred, bonus or "good to have". A skill is in one list only.
` + skillNamingRules + `
seniority: from the title and the experience asked for.
domain: the business domain in one or two words (e.g. "payments", "e-commerce", "developer tools"), or "" if unclear.
experienceMinYears / experienceMaxYears: years of experience asked for, or null when not stated.`

// skillNamingRules are shared by the job and resume readers, so both sides name a skill the same way and
// matching compares like with like.
const skillNamingRules = `Skill names (every skill list):
- One skill per item: split "Java/Spring Boot", "AWS (EC2, S3)" or "React and Redux" into separate items; for
  cloud services list the platform and each named service ("AWS", "AWS Lambda").
- Short canonical names as commonly written: "Go" (not Golang), "JavaScript", "TypeScript", "Node.js", "React",
  "Next.js", "Spring Boot", "PostgreSQL", "MySQL", "MongoDB", "Redis", "Kafka", "Docker", "Kubernetes", "AWS",
  "GCP", "Azure", "REST APIs", "gRPC", "GraphQL", "CI/CD", "Microservices", "Machine Learning", "Power BI", "Excel",
  "Tally", "GST", "Salesforce", "Figma", "AutoCAD", "SAP FICO". Use the same name every time.
- Include languages, frameworks, libraries, databases, cloud services, tools, platforms, protocols, methods and
  practices (e.g. "System Design", "TDD", "Agile"), certifications, licences, and the hard skills of non-tech work
  (e.g. "Bank Reconciliation", "Financial Modelling", "Recruiting", "SEO", "Patient Care").
- Leave out soft skills (communication, teamwork, ownership), job titles, company or product names that aren't
  tools, degrees, and years of experience. A business domain (fintech, payments, e-commerce, KYC) is not a skill
  unless the work itself is that skill (KYC for a compliance analyst).`

const mapFieldSystemPrompt = `You map a job application form field to the key that answers it.
Pick the single key from the list whose meaning matches the field label.
If no key clearly matches, answer "NONE". Never guess between unrelated keys.`

// maxExperienceYears caps the years the model may report.
const maxExperienceYears = 40

// analyzeSchema is the JSON schema every provider must return (structured output).
func analyzeSchema() map[string]any {
	nullableInt := map[string]any{"type": []string{"integer", "null"}, "minimum": 0, "maximum": maxExperienceYears}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"roleCategory":       map[string]any{"type": "string", "enum": RoleCategories},
			"mustHaveSkills":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"niceToHaveSkills":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"seniority":          map[string]any{"type": "string", "enum": Seniorities},
			"domain":             map[string]any{"type": "string"},
			"experienceMinYears": nullableInt,
			"experienceMaxYears": nullableInt,
		},
		"required": []string{
			"roleCategory", "mustHaveSkills", "niceToHaveSkills", "seniority", "domain",
			"experienceMinYears", "experienceMaxYears",
		},
		"additionalProperties": false,
	}
}

func mapFieldSchema(keys []string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"key": map[string]any{"type": "string", "enum": append(append([]string{}, keys...), NoMatchKey)}},
		"required":             []string{"key"},
		"additionalProperties": false,
	}
}

func mapFieldPrompt(label string, keys []string) string {
	return "Form field label: " + label + "\n\nKeys:\n- " + strings.Join(keys, "\n- ")
}

func truncate(s string, maxChars int) string {
	r := []rune(s)
	if maxChars > 0 && len(r) > maxChars {
		return string(r[:maxChars])
	}

	return s
}

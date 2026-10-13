package llm

import "strings"

const analyzeSystemPrompt = `You read job descriptions of any kind (engineering, product, design, data, sales, marketing,
finance, HR, operations, support, legal and more) and extract facts for a job-matching tool.
Return only what the description states or clearly implies. Do not invent requirements.

roleCategory: the main kind of work.
  Engineering: BACKEND, FRONTEND, FULL_STACK (only when both backend and frontend work are required), MOBILE,
  DATA (data engineering), DEVOPS (also SRE, cloud, infrastructure), ML (also AI and data science), QA, SECURITY.
  Other work: PRODUCT (product management), ANALYTICS (data, business and BI analysts), DESIGN (UX, UI, product
  and graphic design), SALES (also business development and account management), MARKETING (also growth, SEO,
  content, brand), SUPPORT (customer success and support), OPERATIONS (also supply chain, procurement, project
  and program management), FINANCE (also accounting, audit, tax), HR (also recruiting, payroll), LEGAL (also
  compliance). OTHER only when none fits.
mustHaveSkills: the skills, tools, technologies, methods and certifications the description requires
  (sections like "requirements", "must have", "you have", "qualifications"). Short canonical names, e.g. "Go",
  "Kubernetes", "SQL", "Power BI", "Figma", "Salesforce", "GST", "Financial Modelling". No soft skills like
  "communication" or "teamwork".
niceToHaveSkills: ones described as a plus, preferred or bonus.
seniority: from the title and the experience asked for.
domain: the business domain in one or two words (e.g. "payments", "e-commerce", "developer tools"), or "" if unclear.
experienceMinYears / experienceMaxYears: years of experience asked for, or null when not stated.`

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

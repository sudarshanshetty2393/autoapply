package matching

import (
	"fmt"
	"math"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	yearsShortPerThird = 3   // each year short of the minimum costs a third
	overqualifiedYears = 3   // this far above the job's top counts as over-qualified
	overqualifiedFit   = 0.8 // experience fit when over-qualified
	experienceShare    = 0.2 // how much experience fit moves the total: 0 fit takes away 20%
	neutralScore       = 0.5
	adjacentRole       = 0.6
	maxMissingShown    = 3
	percent            = 100
)

var tagCategories = []struct {
	category string
	words    []string
}{
	{llm.RoleFullStack, []string{"full stack", "fullstack", "full-stack"}},
	{llm.RoleBackend, []string{"backend", "back-end", "back end", "server", "api"}},
	{llm.RoleFrontend, []string{"frontend", "front-end", "front end", "ui", "web"}},
	{llm.RoleMobile, []string{"mobile", "android", "ios", "flutter", "react native"}},
	{llm.RoleData, []string{"data"}},
	{llm.RoleDevOps, []string{"devops", "sre", "platform", "infra", "cloud"}},
	{llm.RoleML, []string{"ml", "ai", "machine learning"}},
	{llm.RoleQA, []string{"qa", "test", "sdet", "quality"}},
	{llm.RoleSecurity, []string{"security", "appsec", "infosec", "cyber"}},
	{llm.RoleProduct, []string{"product manager", "product management", "product owner", "pm", "apm"}},
	{llm.RoleAnalytics, []string{"analyst", "analytics", "bi", "business intelligence"}},
	{llm.RoleDesign, []string{"design", "designer", "ux"}},
	{llm.RoleSales, []string{"sales", "business development", "account executive", "account manager"}},
	{llm.RoleMarketing, []string{"marketing", "seo", "growth", "content", "brand"}},
	{llm.RoleSupport, []string{"support", "customer success", "customer experience"}},
	{llm.RoleOperations, []string{"operations", "supply chain", "procurement", "logistics", "project manager", "program manager"}},
	{llm.RoleFinance, []string{"finance", "accounting", "accountant", "accounts", "audit", "tax", "fp&a"}},
	{llm.RoleHR, []string{"hr", "human resources", "recruiter", "recruiting", "recruitment", "talent acquisition", "payroll", "people"}},
	{llm.RoleLegal, []string{"legal", "counsel", "lawyer", "compliance"}},
	{llm.RoleEmbedded, []string{"embedded", "firmware", "iot"}},
	{llm.RoleGameDev, []string{"game", "games", "gaming", "unity", "unreal"}},
	{llm.RoleITSupport, []string{"it support", "system administrator", "system admin", "sysadmin", "helpdesk", "desktop support", "dba"}},
	{llm.RoleNetworking, []string{"network", "networking", "telecom"}},
	{llm.RoleERPCRM, []string{"sap", "salesforce", "servicenow", "erp", "crm"}},
	{llm.RoleHardware, []string{"vlsi", "hardware", "electronics", "chip design", "pcb"}},
	{llm.RoleElectrical, []string{"electrical", "power systems", "instrumentation"}},
	{llm.RoleMechanical, []string{"mechanical", "automotive", "cad", "hvac"}},
	{llm.RoleCivil, []string{"civil", "construction", "structural"}},
	{llm.RoleChemical, []string{"chemical", "process engineering"}},
	{llm.RoleMfg, []string{"manufacturing", "production", "quality control"}},
	{llm.RoleField, []string{"field service", "service engineer", "technician"}},
	{llm.RoleSolutions, []string{"solutions", "pre-sales", "presales", "sales engineer"}},
	{llm.RoleBanking, []string{"banking", "credit", "insurance", "risk", "investment"}},
	{llm.RoleConsulting, []string{"consulting", "consultant", "strategy"}},
	{llm.RoleAdmin, []string{"admin", "administration", "office", "executive assistant", "data entry"}},
	{llm.RoleContent, []string{"writing", "writer", "content writing", "copywriting", "editor"}},
	{llm.RoleMedia, []string{"video", "animation", "photography", "media production"}},
	{llm.RoleHealthcare, []string{"healthcare", "nurse", "nursing", "doctor", "medical"}},
	{llm.RolePharma, []string{"pharma", "clinical research", "biotech", "life sciences"}},
	{llm.RoleScience, []string{"research", "scientist", "lab"}},
	{llm.RoleEducation, []string{"teaching", "teacher", "education", "trainer", "tutor"}},
	{llm.RoleHospitality, []string{"hospitality", "hotel", "travel", "chef"}},
	{llm.RoleRetail, []string{"retail", "store", "merchandising"}},
}

// Weights are the four score weights (sum 100) from the search profile.
type Weights struct {
	Role, MustHave, NiceToHave, Similarity float64
}

// ScoreResult is one resume's score against one job.
type ScoreResult struct {
	Total          float64
	Role           float64
	MustHave       float64
	NiceToHave     float64
	Similarity     float64
	SimilarityUsed bool
	MustMatched    int
	MustTotal      int
	Missing        []string
	// Experience is ExperienceFit when both the resume's years and the job's range are known
	Experience     float64
	ExperienceUsed bool
}

// withExperience lowers the total by up to experienceShare for a resume short of (or far above) the job's range.
func (r ScoreResult) withExperience(fit float64, ok bool) ScoreResult {
	if !ok {
		return r
	}
	r.Experience, r.ExperienceUsed = fit, true
	r.Total = math.Round(r.Total*(1-experienceShare*(1-fit))*tenths) / tenths

	return r
}

// ScoreResume scores a resume 0-100 (requirements §5). roleCategories are the kinds of work the resume is for
// (see ResumeCategories). Without both embeddings the similarity weight is shared out over the other three parts.
func ScoreResume(roleCategories map[string]bool, resumeSkills []string, resumeEmbedding []float32,
	analysis entity.JDAnalysis, jdEmbedding []float32, w Weights, similarityFloor float64,
) ScoreResult {
	have := normalizedSet(resumeSkills)

	r := ScoreResult{Role: roleScore(roleCategories, analysis.RoleCategory)}
	r.MustHave, r.MustMatched, r.MustTotal, r.Missing = coverage(analysis.MustHaveSkills, have)
	r.NiceToHave, _, _, _ = coverage(analysis.NiceToHaveSkills, have)

	if len(resumeEmbedding) > 0 && len(resumeEmbedding) == len(jdEmbedding) {
		r.SimilarityUsed = true
		r.Similarity = scaleSimilarity(cosine(resumeEmbedding, jdEmbedding), similarityFloor)
	}

	parts := w.Role*r.Role + w.MustHave*r.MustHave + w.NiceToHave*r.NiceToHave
	total := w.Role + w.MustHave + w.NiceToHave

	if r.SimilarityUsed {
		parts += w.Similarity * r.Similarity
		total += w.Similarity
	}

	if total > 0 {
		r.Total = math.Round(parts/total*percent*tenths) / tenths
	}

	return r
}

// Reason is the one-line explanation saved with a match.
func (r ScoreResult) Reason(resumeName string) string {
	switch {
	case r.MustTotal == 0:
		return fmt.Sprintf("%s resume: no must-have skills listed in the JD", resumeName)
	case len(r.Missing) == 0:
		return fmt.Sprintf("%s resume: all %d must-haves", resumeName, r.MustTotal)
	default:
		missing := r.Missing
		if len(missing) > maxMissingShown {
			missing = missing[:maxMissingShown]
		}
		return fmt.Sprintf("%s resume: %d/%d must-haves; missing %s", resumeName, r.MustMatched, r.MustTotal, strings.Join(missing, ", "))
	}
}

// TagCategories maps a resume's role tags (e.g. "Backend", "SDE-1") to role categories.
func TagCategories(tags []string) map[string]bool {
	found := map[string]bool{}

	for _, tag := range tags {
		t := strings.ToLower(tag)
		for _, tc := range tagCategories {
			for _, word := range tc.words {
				if hasWord(t, word) {
					found[tc.category] = true
				}
			}
		}
	}

	return found
}

// ResumeCategories are the kinds of work a resume is for: what its role tags name, else what the AI read it as
// ("Java backend developer" is backend). With neither, it is unknown and the role part scores neutral, rather than
// assuming the resume is for whatever the search asks.
func ResumeCategories(tags []string, focusRole string) map[string]bool {
	found := TagCategories(tags)
	if len(found) > 0 || focusRole == "" {
		return found
	}

	t := jobtitle.Read(focusRole)
	for _, k := range t.Kinds {
		found[string(k)] = true
	}
	if len(found) == 0 {
		found = TagCategories([]string{focusRole})
	}

	return found
}

// ExperienceFit is how well the resume's full-time years suit the job's required range, 0-1: 1 inside it, falling
// by a third per year short, and 0.8 when far above its top (an over-qualified fit). ok is false when either side
// is unknown.
func ExperienceFit(years *float64, jobMin *int, jobMax *int) (float64, bool) {
	if years == nil || (jobMin == nil && jobMax == nil) {
		return 0, false
	}

	y := *years
	switch {
	case jobMin != nil && y < float64(*jobMin):
		return math.Max(0, 1-(float64(*jobMin)-y)/yearsShortPerThird), true
	case jobMax != nil && y > float64(*jobMax)+overqualifiedYears:
		return overqualifiedFit, true
	default:
		return 1, true
	}
}

func roleScore(categories map[string]bool, jobRole string) float64 {
	switch {
	case len(categories) == 0 || jobRole == "" || jobRole == llm.RoleOther:
		return neutralScore
	case categories[jobRole]:
		return 1
	case relatedToAny(categories, jobRole):
		return adjacentRole
	default:
		return 0
	}
}

// relatedToAny reports whether jobRole is related (jobcategoryenum.Related) to one of the categories.
func relatedToAny(categories map[string]bool, jobRole string) bool {
	for c := range categories {
		if jobcategoryenum.AreRelated(c, jobRole) {
			return true
		}
	}

	return false
}

func coverage(required []string, have map[string]bool) (float64, int, int, []string) {
	if len(required) == 0 {
		return neutralScore, 0, 0, []string{}
	}

	matched := 0
	missing := []string{}

	for _, s := range required {
		if have[strings.ToLower(skills.Default().Normalize(s))] {
			matched++
		} else {
			missing = append(missing, s)
		}
	}

	return float64(matched) / float64(len(required)), matched, len(required), missing
}

// normalizedSet is the resume's skills plus the ones they imply (Spring Boot covers Java), lowercased.
func normalizedSet(values []string) map[string]bool {
	dict := skills.Default()
	normalized := make([]string, 0, len(values))
	for _, v := range values {
		normalized = append(normalized, dict.Normalize(v))
	}

	set := map[string]bool{}
	for _, v := range skills.WithImplied(normalized) {
		set[strings.ToLower(v)] = true
	}

	return set
}

func cosine(a []float32, b []float32) float64 {
	var dot, na, nb float64

	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}

	if na == 0 || nb == 0 {
		return 0
	}

	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// scaleSimilarity maps cosine [floor, 1] to [0, 1]; embeddings of unrelated texts still score ~0.3-0.5.
func scaleSimilarity(cos float64, floor float64) float64 {
	if floor >= 1 {
		return math.Max(0, cos)
	}

	return math.Min(1, math.Max(0, (cos-floor)/(1-floor)))
}

const (
	focusTitleWeight = 2
	focusMustTop     = 5
	focusStackTop    = 6
	focusLeadTop     = 3
	focusTailWeight  = 0.6
)

// FocusFit is how well a resume's focus (the AI's reading: main stack, most important first) fits the job's main
// stack, 0-1: skills named in the job title count double, then the first must-have skills; a skill near the top of
// the resume's stack counts fully, one further down partly. It returns the shared skills too. No focus gives 0.
func FocusFit(title string, analysis entity.JDAnalysis, stack []string) (float64, []string) {
	if len(stack) == 0 {
		return 0, nil
	}

	resumeWeight := map[string]float64{}
	for i, s := range stack {
		if i == focusStackTop {
			break
		}
		w := 1.0
		if i >= focusLeadTop {
			w = focusTailWeight
		}
		resumeWeight[strings.ToLower(s)] = w
	}

	jobWeight := map[string]float64{}
	var order []string
	add := func(skill string, w float64) {
		key := strings.ToLower(skill)
		if _, ok := jobWeight[key]; !ok {
			order = append(order, skill)
		}
		jobWeight[key] = max(jobWeight[key], w)
	}
	for _, s := range skills.Default().Suggest(title, focusMustTop) {
		add(s, focusTitleWeight)
	}
	for i, s := range analysis.MustHaveSkills {
		if i == focusMustTop {
			break
		}
		add(s, 1)
	}

	var got, total float64
	var shared []string
	for _, s := range order {
		w := jobWeight[strings.ToLower(s)]
		total += w
		if rw, ok := resumeWeight[strings.ToLower(s)]; ok {
			got += w * rw
			shared = append(shared, s)
		}
	}

	if total == 0 {
		return 0, nil
	}

	return min(got/total, 1), shared
}

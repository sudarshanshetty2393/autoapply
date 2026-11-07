package matching

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	hoursPerDay  = 24
	tier2        = 2
	tier3        = 3
	unlistedTier = 4
	tenths       = 10

	rankTagged        = 2
	rankDefaultTagged = 3
)

// Candidate is one job with everything the filters need.
type Candidate struct {
	Job          entity.Job
	Company      entity.Company
	Analysis     *entity.JDAnalysis
	JdEmbedding  []float32
	textSkills   []string
	textSkillsOk bool
}

// TextSkills are dictionary skills mentioned anywhere in the JD (computed once per job).
func (c *Candidate) TextSkills() []string {
	if !c.textSkillsOk {
		c.textSkills = skills.Default().Suggest(c.Job.JdText, 0)
		c.textSkillsOk = true
	}

	return c.textSkills
}

// UsableResume is a confirmed, active resume with confirmed skills and its version in use.
type UsableResume struct {
	Resume    entity.Resume
	VersionId string
	Embedding []float32
}

// UserData is everything about one user that matching needs, loaded once per batch.
type UserData struct {
	UserId          string
	Resumes         []UsableResume
	SeenDedup       map[string]bool
	CompanyApplied  map[string]int
	PerCompanyLimit int
	Bands           map[string]map[string]entity.SalaryBand // company → level → band (user's own wins)
}

// Outcome is the result of running one job through one search profile.
type Outcome struct {
	Passed        bool
	NeedsAnalysis bool
	Stage         skipstageenum.SkipStage
	Reason        string
	Tier          int
	Ctc           CtcResult
	Score         ScoreResult
	Resume        *UsableResume
}

type Evaluator struct {
	TieMargin       float64
	SimilarityFloor float64
	UsdToInr        float64
}

// Evaluate runs the filter pipeline in the order of requirements §4.3. Stages that
// don't need the JD analysis run first; NeedsAnalysis means they all passed and
// skills and score are waiting for the analysis.
func (e Evaluator) Evaluate(c *Candidate, p entity.SearchProfile, u *UserData, now time.Time) Outcome {
	checks := []func(*Candidate, entity.SearchProfile, *UserData, time.Time) (skipstageenum.SkipStage, string){
		e.checkDedup, e.checkFreshness, e.checkTitle, e.checkLocation, e.checkExperience, e.checkCompany,
	}

	for _, check := range checks {
		if stage, reason := check(c, p, u, now); reason != "" {
			return Outcome{Stage: stage, Reason: reason}
		}
	}

	ctc, reason := e.checkCtc(c, p, u)
	if reason != "" {
		return Outcome{Stage: skipstageenum.CTC, Reason: reason}
	}

	tier := tierOf(c.Company.ID, p)

	if c.Analysis == nil {
		return Outcome{NeedsAnalysis: true, Tier: tier, Ctc: ctc}
	}

	if reason := checkCategory(c.Analysis.RoleCategory, p.JobCategories); reason != "" {
		return Outcome{Stage: skipstageenum.CATEGORY, Reason: reason}
	}

	if reason := e.checkSkills(c, p); reason != "" {
		return Outcome{Stage: skipstageenum.SKILLS, Reason: reason}
	}

	return e.pickResume(c, p, u, tier, ctc)
}

func (e Evaluator) checkDedup(c *Candidate, _ entity.SearchProfile, u *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	if u.SeenDedup[c.Job.DedupHash] {
		return skipstageenum.DEDUP, fmt.Sprintf("same job at %s already matched", c.Company.Name)
	}

	if u.PerCompanyLimit > 0 && u.CompanyApplied[c.Company.ID] >= u.PerCompanyLimit {
		return skipstageenum.DEDUP, fmt.Sprintf("already applied to %s %d times this period (limit %d)",
			c.Company.Name, u.CompanyApplied[c.Company.ID], u.PerCompanyLimit)
	}

	return "", ""
}

func (e Evaluator) checkFreshness(c *Candidate, p entity.SearchProfile, _ *UserData, now time.Time) (skipstageenum.SkipStage, string) {
	posted := c.Job.FirstSeenAt
	if c.Job.PostedAt != nil {
		posted = *c.Job.PostedAt
	}

	days := int(now.Sub(posted).Hours() / hoursPerDay)
	if days > p.FreshnessDays {
		return skipstageenum.FRESHNESS, fmt.Sprintf("posted %d days ago (limit %d)", days, p.FreshnessDays)
	}

	return "", ""
}

func (e Evaluator) checkTitle(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	for _, w := range p.ExcludedTitleWords {
		if hasWord(c.Job.Title, w) {
			return skipstageenum.TITLE, fmt.Sprintf("title contains %q", w)
		}
	}

	for _, role := range p.TargetRoles {
		if titleMatchesRole(c.Job.Title, role) {
			return "", ""
		}
	}

	return skipstageenum.TITLE, "title does not match your target roles"
}

func (e Evaluator) checkLocation(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	mode := ""
	if c.Job.WorkMode != nil {
		mode = *c.Job.WorkMode
	}

	if mode != "" && !slices.Contains(p.WorkModes, mode) {
		return skipstageenum.LOCATION, fmt.Sprintf("work mode %s is not one you want", mode)
	}

	if len(c.Job.Locations) == 0 || len(p.Locations) == 0 {
		return "", ""
	}

	for _, wanted := range p.Locations {
		if locationMatches(wanted, c.Job.Locations, mode) {
			return "", ""
		}
	}

	return skipstageenum.LOCATION, fmt.Sprintf("location %s is not in your locations", strings.Join(c.Job.Locations, " / "))
}

func (e Evaluator) checkExperience(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	minYears, maxYears := c.experience()
	yours := fmt.Sprintf("you: %d–%d", p.ExperienceMinYears, p.ExperienceMaxYears)

	if minYears != nil && *minYears > p.ExperienceMaxYears {
		return skipstageenum.EXPERIENCE, fmt.Sprintf("needs %d+ years (%s)", *minYears, yours)
	}

	if maxYears != nil && *maxYears < p.ExperienceMinYears {
		return skipstageenum.EXPERIENCE, fmt.Sprintf("for up to %d years (%s)", *maxYears, yours)
	}

	return "", ""
}

// experience prefers the analysed range, then the phrase found at crawl time.
func (c *Candidate) experience() (*int, *int) {
	if c.Analysis != nil && (c.Analysis.ExperienceMinYears != nil || c.Analysis.ExperienceMaxYears != nil) {
		return c.Analysis.ExperienceMinYears, c.Analysis.ExperienceMaxYears
	}

	if c.Job.ExperienceText != nil {
		return llm.ParseExperience(*c.Job.ExperienceText)
	}

	return nil, nil
}

func (e Evaluator) checkCompany(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	if slices.Contains(p.BlockedCompanyIds, c.Company.ID) {
		return skipstageenum.COMPANY, "company is on your blocklist"
	}

	if len(p.CompanyTypes) > 0 && c.Company.CompanyType != nil && !slices.Contains(p.CompanyTypes, *c.Company.CompanyType) {
		return skipstageenum.COMPANY, fmt.Sprintf("company type %s is not one you want", *c.Company.CompanyType)
	}

	return "", ""
}

// checkCtc: listed salary first, else the band for the company and level, else the
// unknown-salary rule (requirements §4.3 step 7, §4.4).
func (e Evaluator) checkCtc(c *Candidate, p entity.SearchProfile, u *UserData) (CtcResult, string) {
	minYears, _ := c.experience()
	result := CtcResult{Source: ctcsourceenum.UNKNOWN, Level: LevelFor(c.Job.Title, c.Analysis, minYears)}

	if low, high, ok := ListedLpa(c.Job, e.UsdToInr); ok {
		result.Source, result.EstimateLpa = ctcsourceenum.LISTED, round1(high)
		if p.MinCtcLpa > 0 && high < p.MinCtcLpa {
			return result, fmt.Sprintf("listed salary up to %.1f LPA is below your %.1f", high, p.MinCtcLpa)
		}
		if p.MaxCtcLpa != nil && low > *p.MaxCtcLpa {
			return result, fmt.Sprintf("listed salary from %.1f LPA is above your maximum %.1f", low, *p.MaxCtcLpa)
		}
		return result, ""
	}

	if band, ok := u.Bands[c.Company.ID][result.Level]; ok {
		result.Source, result.EstimateLpa = ctcsourceenum.BAND, round1(band.MinLpa)
		if p.MinCtcLpa > 0 && band.MinLpa < p.MinCtcLpa {
			return result, fmt.Sprintf("estimated band %.0f–%.0f LPA (%s) is below your %.1f", band.MinLpa, band.MaxLpa, result.Level, p.MinCtcLpa)
		}
		if p.MaxCtcLpa != nil && band.MinLpa > *p.MaxCtcLpa {
			return result, fmt.Sprintf("estimated band from %.0f LPA is above your maximum %.1f", band.MinLpa, *p.MaxCtcLpa)
		}
		return result, ""
	}

	if p.MinCtcLpa <= 0 {
		return result, ""
	}

	switch p.UnknownSalaryRule {
	case unknownsalaryenum.REVIEW:
		result.ForceReview = true
		return result, ""
	case unknownsalaryenum.BAND_ESTIMATE:
		return result, fmt.Sprintf("salary not listed and no band estimate for %s %s", c.Company.Name, result.Level)
	default:
		return result, "salary not listed (your rule: skip)"
	}
}

// categoryLabels name every category in skip reasons, the way the search page names them.
var categoryLabels = map[string]string{
	llm.RoleBackend: "backend", llm.RoleFrontend: "frontend", llm.RoleFullStack: "full stack", llm.RoleMobile: "mobile",
	llm.RoleDevOps: "DevOps & cloud", llm.RoleQA: "QA & testing", llm.RoleSecurity: "cybersecurity",
	llm.RoleEmbedded: "embedded & IoT", llm.RoleGameDev: "game development", llm.RoleITSupport: "IT support & admin",
	llm.RoleNetworking: "networking & telecom", llm.RoleERPCRM: "ERP & CRM",
	llm.RoleData: "data engineering", llm.RoleML: "ML & AI", llm.RoleAnalytics: "data & business analysis",
	llm.RoleHardware: "electronics & chip design", llm.RoleElectrical: "electrical & power",
	llm.RoleMechanical: "mechanical & automotive", llm.RoleCivil: "civil & construction",
	llm.RoleChemical: "chemical & process", llm.RoleMfg: "manufacturing & quality",
	llm.RoleField:   "field service & technician",
	llm.RoleProduct: "product management", llm.RoleSales: "sales & business development",
	llm.RoleSolutions: "solutions & pre-sales", llm.RoleMarketing: "marketing",
	llm.RoleSupport: "customer success & support", llm.RoleOperations: "operations & projects",
	llm.RoleFinance: "finance & accounting", llm.RoleBanking: "banking & insurance", llm.RoleHR: "HR & recruiting",
	llm.RoleLegal: "legal & compliance", llm.RoleConsulting: "consulting & strategy", llm.RoleAdmin: "admin & office",
	llm.RoleDesign: "design", llm.RoleContent: "writing & content", llm.RoleMedia: "media & production",
	llm.RoleHealthcare: "healthcare", llm.RolePharma: "pharma & life sciences", llm.RoleScience: "research & science",
	llm.RoleEducation: "education & training", llm.RoleHospitality: "hospitality & travel", llm.RoleRetail: "retail & stores",
}

// checkCategory skips a job whose category isn't one the search asks for. A job the reader couldn't place
// (OTHER) is let through for the title and score to decide; a related category (jobcategoryenum.Related, e.g.
// full stack next to backend) counts as asked for.
func checkCategory(jobCategory string, wanted []string) string {
	if jobCategory == "" || jobCategory == llm.RoleOther || len(wanted) == 0 || acceptsCategory(wanted, jobCategory) {
		return ""
	}

	return fmt.Sprintf("this is a %s job; your categories are %s", categoryName(jobCategory), categoryNames(wanted))
}

func acceptsCategory(wanted []string, jobCategory string) bool {
	for _, w := range wanted {
		if w == jobCategory || jobcategoryenum.AreRelated(w, jobCategory) {
			return true
		}
	}

	return false
}

func categoryName(c string) string {
	if label, ok := categoryLabels[c]; ok {
		return label
	}

	return strings.ToLower(strings.ReplaceAll(c, "_", " "))
}

func categoryNames(list []string) string {
	names := make([]string, 0, len(list))
	for _, c := range list {
		names = append(names, categoryName(c))
	}

	return strings.Join(names, ", ")
}

func (e Evaluator) checkSkills(c *Candidate, p entity.SearchProfile) string {
	jdSkills := lowerSet(append(append([]string{}, c.Analysis.MustHaveSkills...), c.Analysis.NiceToHaveSkills...))
	for _, s := range c.TextSkills() {
		jdSkills[strings.ToLower(s)] = true
	}

	if len(p.RequiredSkills) > 0 {
		found := false
		for _, s := range p.RequiredSkills {
			if jdSkills[strings.ToLower(s)] {
				found = true
				break
			}
		}
		if !found {
			return fmt.Sprintf("none of your required skills (%s) is mentioned", strings.Join(p.RequiredSkills, ", "))
		}
	}

	if len(p.ExcludedSkills) > 0 && len(c.Analysis.MustHaveSkills) > 0 {
		excluded := lowerSet(p.ExcludedSkills)
		for _, s := range c.Analysis.MustHaveSkills {
			if !excluded[strings.ToLower(s)] {
				return ""
			}
		}
		return fmt.Sprintf("only excluded skills are required (%s)", strings.Join(c.Analysis.MustHaveSkills, ", "))
	}

	return ""
}

// pickResume scores every usable resume and keeps the best; within TieMargin points
// the default resume (or one tagged for the job's role) wins (requirements §5 step 3).
func (e Evaluator) pickResume(c *Candidate, p entity.SearchProfile, u *UserData, tier int, ctc CtcResult) Outcome {
	if len(u.Resumes) == 0 {
		return Outcome{Stage: skipstageenum.SCORE, Reason: "no confirmed, active resume with confirmed skills"}
	}

	w := Weights{
		Role: float64(p.WeightRole), MustHave: float64(p.WeightMustHave),
		NiceToHave: float64(p.WeightNiceToHave), Similarity: float64(p.WeightSimilarity),
	}

	type scored struct {
		resume *UsableResume
		score  ScoreResult
	}

	results := make([]scored, 0, len(u.Resumes))
	for i := range u.Resumes {
		r := &u.Resumes[i]
		results = append(results, scored{r, ScoreResume(ResumeCategories(r.Resume.RoleTags, p.JobCategories), r.Resume.Skills, r.Embedding,
			*c.Analysis, c.JdEmbedding, w, e.SimilarityFloor)})
	}

	slices.SortStableFunc(results, func(a, b scored) int {
		switch {
		case a.score.Total > b.score.Total:
			return -1
		case a.score.Total < b.score.Total:
			return 1
		default:
			return 0
		}
	})

	best := results[0]
	for _, r := range results[1:] {
		if best.score.Total-r.score.Total > e.TieMargin {
			break
		}
		if preferOnTie(r.resume, best.resume, c.Analysis.RoleCategory) {
			best = r
		}
	}

	if best.score.Total < float64(p.MinMatchScore) {
		return Outcome{
			Stage:  skipstageenum.SCORE,
			Reason: fmt.Sprintf("best score %.1f is below your minimum %d (%s)", best.score.Total, p.MinMatchScore, best.resume.Resume.Name),
		}
	}

	return Outcome{Passed: true, Tier: tier, Ctc: ctc, Score: best.score, Resume: best.resume}
}

// preferOnTie: a default resume tagged for the job's role beats any other, then a default one.
func preferOnTie(candidate *UsableResume, current *UsableResume, role string) bool {
	rank := func(r *UsableResume) int {
		tagged := TagCategories(r.Resume.RoleTags)[role]
		switch {
		case r.Resume.IsDefault && tagged:
			return rankDefaultTagged
		case tagged:
			return rankTagged
		case r.Resume.IsDefault:
			return 1
		default:
			return 0
		}
	}

	return rank(candidate) > rank(current)
}

func tierOf(companyId string, p entity.SearchProfile) int {
	switch {
	case slices.Contains(p.Tier1CompanyIds, companyId):
		return 1
	case slices.Contains(p.Tier2CompanyIds, companyId):
		return tier2
	case slices.Contains(p.Tier3CompanyIds, companyId):
		return tier3
	default:
		return unlistedTier
	}
}

func round1(v float64) *float64 {
	r := math.Round(v*tenths) / tenths
	return &r
}

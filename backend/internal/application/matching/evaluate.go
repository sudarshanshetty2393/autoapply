package matching

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/skipstageenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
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
	title        *jobtitle.Title
	place        *place.Place
}

// Title is what the job's title says (read once per job).
func (c *Candidate) Title() jobtitle.Title {
	if c.title == nil {
		t := jobtitle.Read(c.Job.Title)
		c.title = &t
	}

	return *c.title
}

// Place is where the job's locations say the work is (read once per job).
func (c *Candidate) Place() place.Place {
	if c.place == nil {
		mode := ""
		if c.Job.WorkMode != nil {
			mode = *c.Job.WorkMode
		}
		pl := place.Read(c.Job.Locations, mode)
		c.place = &pl
	}

	return *c.place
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
	// Skills used for scoring: the confirmed ones, or the ones read from the resume until the user confirms
	Skills []string
	// the AI's reading of the whole resume (empty until it has read it)
	FocusRole    string
	FocusStack   []string
	FocusSummary string
	// full-time experience read from the resume (nil: not read yet)
	ExperienceYears *float64
}

func (r *UsableResume) scoringSkills() []string {
	if len(r.Skills) > 0 {
		return r.Skills
	}

	return r.Resume.Skills
}

// ResumeChoice is one resume scored for a job: Rank is its score plus its focus fit, used to pick the resume.
type ResumeChoice struct {
	Resume *UsableResume
	Score  ScoreResult
	Fit    float64
	Shared []string
	Rank   float64
}

// UserData is everything about one user that matching needs, loaded once per batch.
type UserData struct {
	UserId string
	// Reviews are the user's fit reviews of this batch's jobs (repository.FitKey); ReviewsLeft is how many more
	// can be asked for this month
	Reviews         map[string]entity.FitReview
	ReviewsLeft     int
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
	// ResumeReason says why Resume was picked; Close are the resumes within the pick margin (a close call the AI
	// may decide), best first; Choices are all scored resumes
	ResumeReason string
	ResumePick   resumepickenum.ResumePick
	Close        []ResumeChoice
	Choices      []ResumeChoice
	// QuickScore is the score before the fit review was blended in; Fit is the review (nil: none yet)
	QuickScore float64
	Fit        *entity.FitReview
}

// useChoice makes ch the match's resume.
func (o *Outcome) useChoice(ch ResumeChoice, pick resumepickenum.ResumePick, reason string) {
	o.Resume, o.Score, o.ResumePick, o.ResumeReason = ch.Resume, ch.Score, pick, reason
}

type Evaluator struct {
	TieMargin       float64
	SimilarityFloor float64
	UsdToInr        float64
	FocusPoints     float64
	PickMargin      float64
	PickMax         int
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

// checkTitle: the title's level must suit the person's experience, and it must name a kind of work they picked
// (or a title they listed). A title that names no kind of work goes on to the job reader, which judges the kind
// by the job's duties.
func (e Evaluator) checkTitle(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	title := c.Title()

	listed := []string{}
	for _, role := range p.TargetRoles {
		if jobtitle.Matches(c.Job.Title, role) {
			listed = append(listed, role)
		}
	}

	for _, w := range p.ExcludedTitleWords {
		// a word the user asked for in a matching title doesn't exclude it ("Staff" in "Member of Technical Staff")
		// (only a role written out in the title counts: "Member of Technical Staff" also matches "Staff Engineer" as a synonym)
		if jobtitle.HasWord(c.Job.Title, w) && !slices.ContainsFunc(listed, func(role string) bool {
			return jobtitle.HasWord(role, w) && jobtitle.HasWord(c.Job.Title, role)
		}) {
			return skipstageenum.TITLE, fmt.Sprintf("title contains %q", w)
		}
	}

	if !slices.Contains(allowedLevels(p), title.Level) {
		return skipstageenum.TITLE, fmt.Sprintf("%s title (your experience: %s)", levelNames[title.Level], experienceLabel(p))
	}

	if len(listed) > 0 || kindWanted(title, p.JobCategories) || (len(title.Kinds) == 0 && !title.Software) {
		return "", ""
	}

	return skipstageenum.TITLE, "title is for " + kindNames(title) + " work, not a kind you picked"
}

// checkLocation: the job's work mode must be one the person wants, and it must be somewhere they can work. A job
// whose place can't be told yet (plain "Remote", or "India" for a city search) passes on to the job reader.
func (e Evaluator) checkLocation(c *Candidate, p entity.SearchProfile, _ *UserData, _ time.Time) (skipstageenum.SkipStage, string) {
	mode := ""
	if c.Job.WorkMode != nil {
		mode = *c.Job.WorkMode
	}

	if mode != "" && !slices.Contains(p.WorkModes, mode) {
		return skipstageenum.LOCATION, fmt.Sprintf("work mode %s is not one you want", mode)
	}

	if len(p.Places) == 0 || (len(c.Job.Locations) == 0 && mode == "") {
		return "", ""
	}

	if fit := placeFit(c, p); fit != place.No {
		return "", ""
	}

	where := strings.Join(c.Job.Locations, " / ")
	if where == "" {
		where = strings.ToLower(mode)
	}

	return skipstageenum.LOCATION, fmt.Sprintf("%s is not where you can work", where)
}

// placeFit is the best answer over the person's places: Yes if any fits; Unknown if none says no for sure.
// A remote job that names no place is judged by its description ("must be based in the US" or "anywhere").
func placeFit(c *Candidate, p entity.SearchProfile) place.Answer {
	best := place.No
	for _, token := range p.Places {
		w, ok := place.ParseWanted(token)
		if !ok {
			continue
		}
		switch c.Place().Fits(w) {
		case place.Yes:
			return place.Yes
		case place.Unknown:
			if w.Kind == place.WantRemoteIndia {
				if fromText := place.RemoteFromIndiaText(c.Job.JdText); fromText != place.Unknown {
					if fromText == place.Yes {
						return place.Yes
					}
					continue
				}
			}
			best = place.Unknown
		}
	}

	return best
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

// pickResume scores every usable resume and ranks them by score plus focus fit (the resume aimed at the job's
// main stack gets up to FocusPoints more); within TieMargin the default resume (or one tagged for the job's role)
// wins. Resumes within PickMargin of the best are a close call, returned in Close for the AI to decide.
func (e Evaluator) pickResume(c *Candidate, p entity.SearchProfile, u *UserData, tier int, ctc CtcResult) Outcome {
	if len(u.Resumes) == 0 {
		return Outcome{Stage: skipstageenum.SCORE, Reason: "no confirmed, active resume with skills"}
	}

	w := Weights{
		Role: float64(p.WeightRole), MustHave: float64(p.WeightMustHave),
		NiceToHave: float64(p.WeightNiceToHave), Similarity: float64(p.WeightSimilarity),
	}

	choices := make([]ResumeChoice, 0, len(u.Resumes))
	for i := range u.Resumes {
		r := &u.Resumes[i]
		score := ScoreResume(ResumeCategories(r.Resume.RoleTags, r.FocusRole), r.scoringSkills(), r.Embedding,
			*c.Analysis, c.JdEmbedding, w, e.SimilarityFloor).
			withExperience(ExperienceFit(r.ExperienceYears, c.Analysis.ExperienceMinYears, c.Analysis.ExperienceMaxYears))
		fit, shared := FocusFit(c.Job.Title, *c.Analysis, r.FocusStack)
		choices = append(choices, ResumeChoice{Resume: r, Score: score, Fit: fit, Shared: shared, Rank: score.Total + e.FocusPoints*fit})
	}

	slices.SortStableFunc(choices, func(a, b ResumeChoice) int {
		switch {
		case a.Rank > b.Rank:
			return -1
		case a.Rank < b.Rank:
			return 1
		default:
			return 0
		}
	})

	// only resumes that reach the minimum can be picked: a resume ranked first for its focus but scoring below the
	// minimum must not hide another that scores above it
	eligible := slices.DeleteFunc(slices.Clone(choices), func(ch ResumeChoice) bool { return ch.Score.Total < float64(p.MinMatchScore) })
	if len(eligible) == 0 {
		top := slices.MaxFunc(choices, func(a, b ResumeChoice) int { return cmp.Compare(a.Score.Total, b.Score.Total) })
		return Outcome{
			Stage:  skipstageenum.SCORE,
			Reason: fmt.Sprintf("best score %.1f is below your minimum %d (%s)", top.Score.Total, p.MinMatchScore, top.Resume.Resume.Name),
		}
	}

	best := 0
	for i := 1; i < len(eligible); i++ {
		if eligible[0].Rank-eligible[i].Rank > e.TieMargin {
			break
		}
		if preferOnTie(eligible[i].Resume, eligible[best].Resume, c.Analysis.RoleCategory) {
			best = i
		}
	}
	if best != 0 {
		eligible[0], eligible[best] = eligible[best], eligible[0]
	}

	top := eligible[0]

	var close []ResumeChoice
	for _, ch := range eligible {
		if top.Rank-ch.Rank <= e.PickMargin && len(close) < max(e.PickMax, 1) {
			close = append(close, ch)
		}
	}
	if len(close) < 2 { //nolint:mnd // a close call needs two resumes
		close = nil
	}

	return Outcome{
		Passed: true, Tier: tier, Ctc: ctc, Score: top.Score, Resume: top.Resume,
		ResumeReason: choiceReason(top, len(choices)), ResumePick: resumepickenum.SCORE, Close: close, Choices: choices,
	}
}

// choiceReason explains a score-based pick: the focus it shares with the job, or that it scored best.
func choiceReason(ch ResumeChoice, resumes int) string {
	name := ch.Resume.Resume.Name
	switch {
	case len(ch.Shared) > 0 && ch.Resume.FocusRole != "":
		return fmt.Sprintf("%s: %s; its main stack has %s", name, ch.Resume.FocusRole, strings.Join(ch.Shared, ", "))
	case len(ch.Shared) > 0:
		return fmt.Sprintf("%s: its main stack has %s", name, strings.Join(ch.Shared, ", "))
	case resumes > 1:
		return fmt.Sprintf("%s: the best score of your %d resumes", name, resumes)
	default:
		return fmt.Sprintf("%s: your only usable resume", name)
	}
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

package apply

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/genderenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
)

// Profile keys a form field can map to.
const (
	keyFullName       = "full_name"
	keyFirstName      = "first_name"
	keyLastName       = "last_name"
	keyPreferredName  = "preferred_name"
	keyEmail          = "email"
	keyPhone          = "phone"
	keyPhoneLocal     = "phone_local"
	keyPhoneCountry   = "phone_country"
	keyCity           = "city"
	keyAddress        = "address"
	keyLinkedin       = "linkedin"
	keyGithub         = "github"
	keyPortfolio      = "portfolio"
	keyLeetcode       = "leetcode"
	keyCompany        = "current_company"
	keyTitle          = "current_title"
	keyTotalExp       = "total_experience_years"
	keyRelevantExp    = "relevant_experience_years"
	keyCurrentCtc     = "current_ctc"
	keyExpectedCtc    = "expected_ctc"
	keyNoticeDays     = "notice_period_days"
	keyJoinNow        = "can_join_immediately"
	keyLastWorkingDay = "last_working_day"
	keyRelocate       = "willing_to_relocate"
	keySponsorship    = "needs_sponsorship"
	keyCitizenship    = "citizenship"
	keyWorkPermit     = "work_permit"
	keyDegree         = "degree"
	keyBranch         = "branch"
	keyCollege        = "college"
	keyUniversity     = "university"
	keyGraduationYear = "graduation_year"
	keyCgpa           = "cgpa"
	keyTenth          = "tenth_score"
	keyTwelfth        = "twelfth_score"
	keyBirthDate      = "date_of_birth"
	keyGender         = "gender"
	keyEthnicity      = "ethnicity"
	keyVeteran        = "veteran"
	keyDisability     = "disability"

	monthsPerYear  = 12
	rupeesPerLakh  = 100000
	answerYes      = "Yes"
	answerNo       = "No"
	answerOther    = "Other"
	preferNotToSay = "PREFER_NOT_TO_SAY"
)

type labelRule struct {
	pattern *regexp.Regexp
	key     string
}

// labelRules map normalized labels to profile keys, most specific first.
var labelRules = []labelRule{
	{regexp.MustCompile(`^preferred (first )?name`), keyPreferredName},
	{regexp.MustCompile(`^(legal )?(first|given) name`), keyFirstName},
	{regexp.MustCompile(`^(legal )?(last|family) name|^surname`), keyLastName},
	{regexp.MustCompile(`^(your )?(full |legal )?name$|^full name`), keyFullName},
	{regexp.MustCompile(`^e ?mail( address| id)?$|^your e ?mail`), keyEmail},
	{regexp.MustCompile(`^(phone|mobile|contact)( number| no)?$|^(phone|mobile) number|^mobile phone( number)?$`), keyPhone},
	{regexp.MustCompile(`linkedin`), keyLinkedin},
	{regexp.MustCompile(`github`), keyGithub},
	{regexp.MustCompile(`leetcode`), keyLeetcode},
	{regexp.MustCompile(`^(portfolio|personal website|website|personal site|blog)( url| link)?$`), keyPortfolio},
	{regexp.MustCompile(`^(current|present|most recent) (company|employer|organi[sz]ation)|^(company|employer) name$`), keyCompany},
	{regexp.MustCompile(`^(current|present) (job )?(title|role|designation|position)`), keyTitle},
	{regexp.MustCompile(`^(current )?(city|location)( city)?$|^location city$|^where are you (currently )?(located|based)`), keyCity},
	{regexp.MustCompile(`^(current |residential )?address`), keyAddress},
	{regexp.MustCompile(`(current|present) (ctc|compensation|salary|annual (ctc|compensation|salary))`), keyCurrentCtc},
	{regexp.MustCompile(`expected (ctc|compensation|salary)|salary expectation|compensation expectation`), keyExpectedCtc},
	{regexp.MustCompile(`notice period`), keyNoticeDays},
	{regexp.MustCompile(`join immediately|immediate joiner`), keyJoinNow},
	{regexp.MustCompile(`last working (day|date)`), keyLastWorkingDay},
	{regexp.MustCompile(`relevant (years of )?experience`), keyRelevantExp},
	{regexp.MustCompile(`^(total )?(years of )?(work |professional |industry )?experience( in years)?$|` +
		`^total (years of )?(work )?experience|` +
		`^how many years of (total |professional |work )?experience do you have$`), keyTotalExp},
	{regexp.MustCompile(`relocat`), keyRelocate},
	{regexp.MustCompile(`sponsorship`), keySponsorship},
	{regexp.MustCompile(`citizenship|nationality`), keyCitizenship},
	{regexp.MustCompile(`work permit`), keyWorkPermit},
	{regexp.MustCompile(`highest (degree|qualification|education)|^degree|^qualification`), keyDegree},
	{regexp.MustCompile(`^(branch|major|specialization|field of study|discipline)`), keyBranch},
	{regexp.MustCompile(`^(university|universities)( name)?$|^name of (the )?university$`), keyUniversity},
	{regexp.MustCompile(`^(college|school|institute|institution)( name)?$|` +
		`^name of (the )?(college|school|institute|institution)$`), keyCollege},
	{regexp.MustCompile(`graduation year|year of graduation|passing year|year of passing`), keyGraduationYear},
	{regexp.MustCompile(`\bc?gpa\b`), keyCgpa},
	{regexp.MustCompile(`\b(10th|tenth|ssc)\b`), keyTenth},
	{regexp.MustCompile(`\b(12th|twelfth|hsc|puc)\b`), keyTwelfth},
	{regexp.MustCompile(`date of birth|^dob$|birth date`), keyBirthDate},
	{regexp.MustCompile(`^gender|gender identity`), keyGender},
	{regexp.MustCompile(`\brace\b|ethnicity|hispanic|latino`), keyEthnicity},
	{regexp.MustCompile(`veteran`), keyVeteran},
	{regexp.MustCompile(`disabilit`), keyDisability},
}

var (
	// a question about another country's work rights is not answered from the (India) profile
	foreignCountry = regexp.MustCompile(`\b(us|usa|u s|united states|america|canada|uk|united kingdom|europe|eu|germany|ireland|` +
		`australia|singapore|netherlands|france|japan|mexico|brazil)\b`)
	countryBound = map[string]bool{keySponsorship: true, keyRelocate: true, keyCitizenship: true, keyWorkPermit: true}

	skillYearsPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?:years?|yrs) of (?:hands on |professional |relevant |work |industry )?experience ` +
			`(?:do you have )?(?:with|in|using|on) (.+)`),
		regexp.MustCompile(`how many years (?:of )?(?:experience )?(?:do you have )?(?:with|in|using|working with) (.+)`),
		regexp.MustCompile(`^(?:your )?experience (?:with|in) (.+?) (?:in years|years)$`),
	}

	basedInQuestion = regexp.MustCompile(`^are you (currently )?(based|located|living|residing|staying) ` +
		`(out of|in|at|near|around) (the )?(.+?)( city)?$`)

	// cityAliases folds old and new city names so "Bangalore" matches "Bengaluru"
	cityAliases = map[string]string{
		"bangalore": "bengaluru", "gurgaon": "gurugram", "bombay": "mumbai", "madras": "chennai", "calcutta": "kolkata",
		"new delhi": "delhi", "ncr": "delhi", "delhi ncr": "delhi",
	}

	phoneCountries = map[string]string{
		"+91": "India", "+1": "United States", "+44": "United Kingdom", "+65": "Singapore", "+971": "United Arab Emirates",
		"+49": "Germany", "+61": "Australia", "+353": "Ireland", "+31": "Netherlands", "+33": "France", "+81": "Japan",
	}

	genderNames = map[genderenum.Gender]string{
		genderenum.MALE: "Male", genderenum.FEMALE: "Female", genderenum.NON_BINARY: "Non-binary",
		genderenum.OTHER: "Other", genderenum.PREFER_NOT_TO_SAY: applier.DeclineValue,
	}
)

// keyForLabel finds the profile key for a label, or "".
func keyForLabel(label string) string {
	norm := applier.NormalizeText(label)

	for _, r := range labelRules {
		if !r.pattern.MatchString(norm) {
			continue
		}
		if countryBound[r.key] && foreignCountry.MatchString(norm) {
			return ""
		}
		return r.key
	}

	return ""
}

// skillInLabel returns the skill phrase of "years of experience with X" questions.
func skillInLabel(label string) string {
	norm := strings.ToLower(strings.TrimSpace(label))

	for _, re := range skillYearsPatterns {
		if m := re.FindStringSubmatch(norm); m != nil {
			return strings.Trim(m[1], " ?.:*")
		}
	}

	return ""
}

// basedInAnswer answers "Are you based out of Bangalore?" from the profile's current city.
func basedInAnswer(p entity.Profile, label string) string {
	m := basedInQuestion.FindStringSubmatch(applier.NormalizeText(label))
	city := cityKey(str(p.CurrentCity))
	if m == nil || city == "" {
		return ""
	}

	if cityKey(m[5]) == city {
		return answerYes
	}

	return answerNo
}

func cityKey(city string) string {
	norm := applier.NormalizeText(city)
	if alias, ok := cityAliases[norm]; ok {
		return alias
	}

	return norm
}

// profileValue returns the profile's answer for key, formatted for field f.
func profileValue(p entity.Profile, key string, f applier.Field) (string, bool) {
	if v, ok := identityValue(p, key); ok {
		return v, v != ""
	}

	if v, ok := workValue(p, key, f); ok {
		return v, v != ""
	}

	return educationValue(p, key)
}

func identityValue(p entity.Profile, key string) (string, bool) {
	first, last := splitName(str(p.FullName))

	switch key {
	case keyFullName:
		return str(p.FullName), true
	case keyFirstName, keyPreferredName:
		return first, true
	case keyLastName:
		return last, true
	case keyEmail:
		return str(p.ContactEmail), true
	case keyPhone:
		return strings.TrimSpace(str(p.PhoneCountryCode) + " " + str(p.PhoneNumber)), p.PhoneNumber != nil
	case keyPhoneLocal:
		return str(p.PhoneNumber), true
	case keyPhoneCountry:
		return phoneCountries[str(p.PhoneCountryCode)], true
	case keyCity:
		return str(p.CurrentCity), true
	case keyAddress:
		return str(p.Address), true
	case keyLinkedin:
		return str(p.LinkedinURL), true
	case keyGithub:
		return str(p.GithubURL), true
	case keyPortfolio:
		return str(p.PortfolioURL), true
	case keyLeetcode:
		return str(p.LeetcodeURL), true
	case keyBirthDate:
		return str(p.DateOfBirth), true
	case keyGender:
		return genderNames[genderenum.Gender(str(p.Gender))], true
	case keyEthnicity:
		return declineOr(p.Ethnicity), true
	case keyVeteran:
		return declineOr(p.VeteranStatus), true
	case keyDisability:
		return declineOr(p.DisabilityStatus), true
	}

	return "", false
}

func workValue(p entity.Profile, key string, f applier.Field) (string, bool) {
	switch key {
	case keyCompany:
		return str(p.CurrentCompany), true
	case keyTitle:
		return str(p.CurrentTitle), true
	case keyTotalExp:
		return years(p.TotalExpMonths), true
	case keyRelevantExp:
		return years(p.RelevantExpMonths), true
	case keyCurrentCtc:
		return ctc(p.CurrentCtcLpa, f), true
	case keyExpectedCtc:
		return ctc(p.ExpectedCtcLpa, f), true
	case keyNoticeDays:
		return intStr(p.NoticePeriodDays), true
	case keyJoinNow:
		return yesNo(p.CanJoinImmediately), true
	case keyLastWorkingDay:
		return str(p.LastWorkingDay), true
	case keyRelocate:
		return yesNo(p.WillingToRelocate), true
	case keySponsorship:
		return yesNo(p.NeedsSponsorship), true
	case keyCitizenship:
		return str(p.Citizenship), true
	case keyWorkPermit:
		return str(p.WorkPermitStatus), true
	}

	return "", false
}

func educationValue(p entity.Profile, key string) (string, bool) {
	var v string

	switch key {
	case keyDegree:
		v = str(p.Degree)
	case keyBranch:
		v = str(p.Branch)
	case keyCollege:
		v = firstSet(p.College, p.University)
	case keyUniversity:
		v = firstSet(p.University, p.College)
	case keyGraduationYear:
		v = intStr(p.GraduationYear)
	case keyCgpa:
		v = str(p.Cgpa)
	case keyTenth:
		v = str(p.TenthScore)
	case keyTwelfth:
		v = str(p.TwelfthScore)
	}

	return v, v != ""
}

// firstSet is the first value that is set, or "".
func firstSet(values ...*string) string {
	for _, v := range values {
		if s := str(v); s != "" {
			return s
		}
	}

	return ""
}

// institutionAnswers are the answers to try, in order, for a college or university field: the one it names,
// the other one, then "Other" (school lists rarely have every Indian college).
func institutionAnswers(p entity.Profile, key string) []string {
	var answers []string

	switch key {
	case keyCollege:
		answers = []string{str(p.College), str(p.University)}
	case keyUniversity:
		answers = []string{str(p.University), str(p.College)}
	default:
		return nil
	}

	return append(answers, answerOther)
}

// profileKeys lists every key profileValue understands (offered to the LLM mapper).
var profileKeys = []string{
	keyFullName, keyFirstName, keyLastName, keyEmail, keyPhone, keyCity, keyAddress, keyLinkedin, keyGithub, keyPortfolio,
	keyLeetcode, keyCompany, keyTitle, keyTotalExp, keyRelevantExp, keyCurrentCtc, keyExpectedCtc, keyNoticeDays, keyJoinNow,
	keyLastWorkingDay, keyRelocate, keySponsorship, keyCitizenship, keyWorkPermit, keyDegree, keyBranch, keyCollege,
	keyUniversity, keyGraduationYear, keyCgpa, keyTenth, keyTwelfth, keyBirthDate, keyGender,
}

func splitName(full string) (string, string) {
	parts := strings.Fields(full)
	if len(parts) < 2 { //nolint:mnd // first + last
		return full, ""
	}

	return parts[0], strings.Join(parts[1:], " ")
}

func years(months *int) string {
	if months == nil {
		return ""
	}

	return strconv.FormatFloat(float64(*months)/monthsPerYear, 'f', -1, 64)
}

// ctc writes LPA as the field expects: a plain number for "in LPA" labels, rupees for
// number inputs, "18 LPA" otherwise.
func ctc(lpa *float64, f applier.Field) string {
	if lpa == nil {
		return ""
	}

	label := strings.ToLower(f.Label)
	number := strconv.FormatFloat(*lpa, 'f', -1, 64)

	switch {
	case strings.Contains(label, "lpa") || strings.Contains(label, "lakh"):
		return number
	case f.InputType == "number" || strings.Contains(label, "inr") || strings.Contains(label, "rupee"):
		return fmt.Sprintf("%.0f", *lpa*rupeesPerLakh)
	default:
		return number + " LPA"
	}
}

func yesNo(b *bool) string {
	switch {
	case b == nil:
		return ""
	case *b:
		return answerYes
	default:
		return answerNo
	}
}

func declineOr(v string) string {
	if v == "" || v == preferNotToSay {
		return applier.DeclineValue
	}

	return v
}

func intStr(v *int) string {
	if v == nil {
		return ""
	}

	return strconv.Itoa(*v)
}

func str(v *string) string {
	if v == nil {
		return ""
	}

	return strings.TrimSpace(*v)
}

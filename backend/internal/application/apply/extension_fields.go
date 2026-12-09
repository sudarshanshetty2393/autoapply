package apply

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// How the extension should treat each field it asked about.
const (
	FieldFilled   = "FILLED"    // answered from the user's own data
	FieldCheck    = "CHECK"     // a likely answer: the user looks at it before going on
	FieldNeedsYou = "NEEDS_YOU" // required and nothing answers it
	FieldYours    = "YOURS"     // always left to the user (terms and consent boxes)
	FieldKept     = "KEPT"      // the site already filled it; left as it is
	FieldSkipped  = "SKIPPED"   // optional and nothing answers it
)

// Where an extension answer came from, besides the mapper's sources.
const (
	SourceResume  = "resume"
	SourceDefault = "default"
	SourceToday   = "today"
)

const (
	maxResumeSkillChoices = 25
	answerMobile          = "Mobile"
	todayLayout           = "01/02/2006"
	maxQuoted             = 60
	maxParallelAnswers    = 6
)

// ExtensionField is one question on the page the extension is filling, as it scanned it.
type ExtensionField struct {
	Ref string `json:"ref" validate:"required,max=100"`
	// Label is the question as shown; Section the group it sits in ("Education 1", "Work Experience 2")
	Label     string   `json:"label" validate:"max=500"`
	Section   string   `json:"section" validate:"max=120"`
	Kind      string   `json:"kind" validate:"required,oneof=text textarea select combobox multiselect radio checkbox file date"`
	InputType string   `json:"inputType" validate:"max=40"`
	Required  bool     `json:"required"`
	Options   []string `json:"options" validate:"max=300,dive,max=300"`
	// Value is what the field holds already (filled by the site, or from the resume Workday read)
	Value string `json:"value" validate:"max=2000"`
}

// ResolveFieldsRequest asks for answers to the fields of one form step.
type ResolveFieldsRequest struct {
	Step   string           `json:"step" validate:"max=120"`
	Fields []ExtensionField `json:"fields" validate:"required,min=1,max=200,dive"`
}

// ResolvedField is the answer for one field: Text for text and single choices, Choices for multi-selects and
// checkbox groups, Alternates to try in order when a typed search finds nothing for Text.
type ResolvedField struct {
	Ref        string   `json:"ref"`
	Status     string   `json:"status"`
	Text       string   `json:"text,omitempty"`
	Choices    []string `json:"choices,omitempty"`
	Alternates []string `json:"alternates,omitempty"`
	Source     string   `json:"source,omitempty"`
	Note       string   `json:"note,omitempty"`
}

type ResolveFieldsResponse struct {
	Fields     []ResolvedField `json:"fields"`
	ResumeName string          `json:"resumeName"`
	ResumeURL  string          `json:"resumeUrl"`
}

var (
	consentLabel = regexp.MustCompile(`\b(i agree|i accept|i consent|i acknowledge|i certify|i confirm|i understand|` +
		`i have read|i ve read|terms (and|&) conditions|terms of (use|service)|privacy (policy|notice|statement)|consent|` +
		`acknowledg|attest)`)
	resumeFileLabel  = regexp.MustCompile(`\b(resume|cv|curriculum vitae)\b`)
	otherFileLabel   = regexp.MustCompile(`cover|additional|attachments|portfolio|transcript|certificate|other|photo|id proof|work sample`)
	harmlessCheckbox = regexp.MustCompile(`^i (currently|still) work here$|^current(ly)? (job|employer|position)$|^same as `)
	hearAboutLabel   = regexp.MustCompile(`how did you (hear|learn|find out) (about|of)|source of (application|referral)|^source$`)
	formerStaffLbl   = regexp.MustCompile(`(previously|ever|formerly|before|in the past) .*(work|employ)|` +
		`(current|former|ex) employee|employed by .* before`)
	phoneTypeLabel = regexp.MustCompile(`phone device type|^phone type$|^device type$`)
	currencyLabel  = regexp.MustCompile(`^(salary )?currency$|currency code`)
	phoneCodeLabel = regexp.MustCompile(`country phone code|phone country code|^country code$|^dialing code$`)
	phoneLabel     = regexp.MustCompile(`^(phone|mobile|contact)( number| no)?$|^(phone|mobile) number|^mobile phone( number)?$`)
	countryLabel   = regexp.MustCompile(`^country( region)?$|country phone code|^phone country( code)?$|^country code$`)
	skillsLabel    = regexp.MustCompile(`^(type to add )?skills?$|^add skills?$`)
	dateLabel      = regexp.MustCompile(`^(today s )?date$|^signature date$|^date signed$`)
	workSection    = regexp.MustCompile(`work experience|employment|job history|work history`)
	educationSect  = regexp.MustCompile(`education`)
	selfIdentify   = regexp.MustCompile(`self identif|disabilit`)
	firstOfSection = regexp.MustCompile(`\b1$`)
	workLabelRules = []labelRule{
		{regexp.MustCompile(`^job title|^title$|^position`), keyTitle},
		{regexp.MustCompile(`^company|^employer`), keyCompany},
	}
	educationLabelRules = []labelRule{
		{regexp.MustCompile(`^(school|university|college|institution)`), keyCollege},
		{regexp.MustCompile(`^degree`), keyDegree},
		{regexp.MustCompile(`^(field of study|major|specialization|discipline)`), keyBranch},
		{regexp.MustCompile(`gpa|overall result|grade`), keyCgpa},
		{regexp.MustCompile(`^(to|end)( date)?\b|actual or expected|graduation`), keyGraduationYear},
	}
	phoneTypeAnswers = []string{answerMobile, "Mobile Phone", "Cell", "Personal"}
	hearAboutAnswers = []string{
		"Company Website", "Career Site", "Careers Website", "Company Career Site", "Job Board", "LinkedIn", "Other",
	}
)

// ResolveFields answers the fields of one form step for the extension, the same way the bot answers its forms,
// plus what multi-step forms like Workday ask: the source of the application, the phone type, earlier
// employment and the resume's skills. Terms and consent boxes are always left to the user.
func (s *applyService) ResolveFields(
	ctx context.Context, userId string, id string, req ResolveFieldsRequest,
) (ResolveFieldsResponse, httperror.AppError) {
	item, err := s.waitingItem(ctx, nil, userId, id)
	if err != nil {
		return ResolveFieldsResponse{}, err
	}

	job, err := s.repo.JobRepository.GetById(ctx, item.JobId, nil)
	if err != nil {
		return ResolveFieldsResponse{}, err
	}
	jdHash := ""
	if job != nil {
		jdHash = job.JdHash
	}

	company := ""
	if c, err := s.repo.CompanyRepository.GetById(ctx, item.CompanyId, nil); err != nil {
		return ResolveFieldsResponse{}, err
	} else if c != nil {
		company = c.Name
	}

	m, err := s.buildMapper(ctx, userId, item.ResumeId, jdHash, company)
	if err != nil {
		return ResolveFieldsResponse{}, err
	}

	resumeName, resumeSkills, err := s.resumeForItem(ctx, *item)
	if err != nil {
		return ResolveFieldsResponse{}, err
	}

	r := extensionResolver{
		mapper: m, step: applier.NormalizeText(req.Step), resumeName: resumeName, skills: resumeSkills, now: s.now,
		splitPhone: hasPhoneCodeField(req.Fields),
	}
	resp := ResolveFieldsResponse{
		Fields: make([]ResolvedField, len(req.Fields)), ResumeName: resumeName, ResumeURL: resumePathPrefix + id + "/resume",
	}

	// questions are answered side by side, within a time limit: the ones the AI matches each wait on a provider,
	// and a slow provider must not keep the user waiting
	if s.settings.ExtensionAnswerTime > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.settings.ExtensionAnswerTime)
		defer cancel()
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, maxParallelAnswers)
	for i, f := range req.Fields {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			// a goroutine isn't covered by the server's panic recovery: one question's failure leaves it to the user
			defer func() {
				if p := recover(); p != nil {
					logger.GetLogger().ErrorCtx(ctx, "answering %q panicked: %v", f.Label, p)
					resp.Fields[i] = ResolvedField{Ref: f.Ref, Status: FieldNeedsYou, Note: "Could not answer this one"}
				}
			}()
			resp.Fields[i] = r.resolve(ctx, f)
		}()
	}
	wg.Wait()

	return resp, nil
}

// resumeForItem is the chosen resume's file name and its skills (confirmed, else the AI's suggestions).
func (s *applyService) resumeForItem(ctx context.Context, item entity.ManualApplyItem) (string, []string, httperror.AppError) {
	version, err := s.repo.ResumeVersionRepository.GetById(ctx, item.ResumeVersionId, nil)
	if err != nil {
		return "", nil, err
	}

	resume, err := s.repo.ResumeRepository.GetById(ctx, item.UserId, item.ResumeId, nil)
	if err != nil {
		return "", nil, err
	}

	name := ""
	var list []string
	if version != nil {
		name, list = version.FileName, version.SuggestedSkills
	}
	if resume != nil && len(resume.Skills) > 0 {
		list = resume.Skills
	}
	if len(list) > maxResumeSkillChoices {
		list = list[:maxResumeSkillChoices]
	}

	return name, append([]string{}, list...), nil
}

type extensionResolver struct {
	mapper     *mapper
	step       string
	resumeName string
	skills     []string
	now        func() time.Time
	// splitPhone: the step asks for the country code in its own field, so a phone number is the local number only
	splitPhone bool
}

func hasPhoneCodeField(fields []ExtensionField) bool {
	for _, f := range fields {
		if phoneCodeLabel.MatchString(applier.NormalizeText(f.Label)) {
			return true
		}
	}

	return false
}

func (r extensionResolver) resolve(ctx context.Context, ef ExtensionField) ResolvedField {
	label := applier.NormalizeText(ef.Label)
	section := applier.NormalizeText(ef.Section)
	out := ResolvedField{Ref: ef.Ref}

	switch {
	case ef.Kind == string(applier.KindCheckbox) && yoursToTick(label, ef.Options), consentQuestion(ef.Kind, label):
		out.Status, out.Note = FieldYours, "Read it and tick it yourself"
		return out
	case ef.Kind == string(applier.KindFile):
		// only the resume upload gets the resume: never a cover letter, transcript or "additional attachments"
		if r.resumeName == "" || (otherFileLabel.MatchString(label) && !resumeFileLabel.MatchString(label)) {
			return r.unanswered(ef, out)
		}
		out.Status, out.Text, out.Source = FieldFilled, r.resumeName, SourceResume
		return out
	}

	answer, ok := r.answer(ctx, ef, label, section)
	if strings.TrimSpace(ef.Value) != "" {
		return r.withCurrentValue(ef, section, answer, ok)
	}
	if !ok {
		return r.unanswered(ef, out)
	}

	return answer
}

// withCurrentValue decides what to do with a field the site already filled: an education entry read from the
// resume is corrected from the profile; everything else is kept.
func (r extensionResolver) withCurrentValue(ef ExtensionField, section string, answer ResolvedField, ok bool) ResolvedField {
	kept := ResolvedField{Ref: ef.Ref, Status: FieldKept}
	if !ok || len(answer.Choices) > 0 {
		return kept
	}
	if applier.NormalizeText(answer.Text) == applier.NormalizeText(ef.Value) {
		answer.Status = FieldFilled
		return answer
	}
	if educationSect.MatchString(section) && firstOfSection.MatchString(section) {
		answer.Status, answer.Note = FieldCheck, "Changed from "+quoted(ef.Value)+" to match your profile"
		return answer
	}

	return kept
}

func (r extensionResolver) unanswered(ef ExtensionField, out ResolvedField) ResolvedField {
	if ef.Required {
		out.Status, out.Note = FieldNeedsYou, "Nothing in your profile or answers fits this"
		return out
	}

	out.Status = FieldSkipped

	return out
}

// answer finds a value: the multi-step form rules first, then the bot's field mapper.
func (r extensionResolver) answer(ctx context.Context, ef ExtensionField, label string, section string) (ResolvedField, bool) {
	f := applier.Field{Ref: ef.Ref, Label: ef.Label, Kind: fieldKind(ef), InputType: ef.InputType, Required: ef.Required, Options: ef.Options}
	out := ResolvedField{Ref: ef.Ref}

	if a, ok := r.sectionRule(f, ef, label, section); ok {
		out.Text, out.Choices, out.Alternates, out.Source, out.Status = a.value.Text, a.value.Choices, a.value.Alternates, a.source, a.status
		return out, true
	}

	if workSection.MatchString(section) {
		return out, false // other work history fields come from the resume Workday read, or from the user
	}

	v, ok := r.mapper.valueFor(ctx, f)
	if !ok {
		return out, false
	}

	out.Text, out.Choices, out.Alternates, out.Source, out.Status = v.Text, v.Choices, v.Alternates, v.Source, statusFor(v.Source)

	return out, true
}

// ruleAnswer is a value from one of the multi-step form rules, with where it came from and how sure it is.
type ruleAnswer struct {
	value  applier.Value
	source string
	status string
}

// sectionRule answers fields by the group they sit in: skills, and the first work and education entries.
func (r extensionResolver) sectionRule(f applier.Field, ef ExtensionField, label string, section string) (ruleAnswer, bool) {
	switch {
	case ef.Kind == "multiselect" && (skillsLabel.MatchString(label) || section == "skills"):
		if len(r.skills) == 0 {
			return ruleAnswer{}, false
		}
		return ruleAnswer{value: applier.Value{Choices: r.skills}, source: SourceResume, status: FieldFilled}, true

	case workSection.MatchString(section):
		return r.entryRule(f, workLabelRules, label, section)

	case educationSect.MatchString(section):
		return r.entryRule(f, educationLabelRules, label, section)
	}

	return r.questionRule(f, label, section)
}

// entryRule fills the first entry of a repeated group (work experience, education) from the profile.
func (r extensionResolver) entryRule(f applier.Field, rules []labelRule, label string, section string) (ruleAnswer, bool) {
	key := keyFor(rules, label)
	if key == "" || !firstOfSection.MatchString(section) {
		return ruleAnswer{}, false
	}

	return r.fromKey(f, key)
}

// questionRule answers the questions multi-step forms ask that the bot's one-page forms rarely do.
func (r extensionResolver) questionRule(f applier.Field, label string, section string) (ruleAnswer, bool) {
	switch {
	case hearAboutLabel.MatchString(label):
		if raw, source := r.mapper.fromAnswerBank(f.Label); raw != "" {
			v, ok := adapt(f, raw, source)
			return ruleAnswer{value: v, source: source, status: FieldFilled}, ok
		}
		return r.firstOption(f, hearAboutAnswers, ruleAnswer{source: SourceDefault, status: FieldCheck})

	case formerStaffLbl.MatchString(label):
		answer := answerNo
		current := applier.NormalizeText(str(r.mapper.profile.CurrentCompany))
		if current != "" && strings.Contains(current, applier.NormalizeText(r.mapper.company)) {
			answer = answerYes
		}
		return r.firstOption(f, []string{answer}, ruleAnswer{source: SourceProfile, status: FieldCheck})

	case phoneTypeLabel.MatchString(label):
		return r.firstOption(f, phoneTypeAnswers, ruleAnswer{source: SourceDefault, status: FieldFilled})

	case countryLabel.MatchString(label):
		return r.fromKey(f, keyPhoneCountry)

	case currencyLabel.MatchString(label):
		return r.firstOption(f, []string{"INR", "Indian Rupee", "₹"}, ruleAnswer{source: SourceDefault, status: FieldFilled})

	case r.splitPhone && phoneLabel.MatchString(label):
		return r.fromKey(f, keyPhoneLocal)

	case dateLabel.MatchString(label) && (selfIdentify.MatchString(section) || selfIdentify.MatchString(r.step)):
		return ruleAnswer{value: applier.Value{Text: r.now().Format(todayLayout)}, source: SourceToday, status: FieldFilled}, true
	}

	return ruleAnswer{}, false
}

// fromKey answers from one profile key; a college or university also tries the other one, then "Other".
func (r extensionResolver) fromKey(f applier.Field, key string) (ruleAnswer, bool) {
	var tries []string
	if inst := institutionAnswers(r.mapper.profile, key); inst != nil {
		tries = inst
	} else if v, ok := profileValue(r.mapper.profile, key, f); ok {
		tries = []string{v}
	}

	return r.firstOption(f, tries, ruleAnswer{source: SourceProfile, status: FieldFilled})
}

// firstOption fits the first answer that the field accepts; a dropdown searched by typing gets the rest as
// alternates. how carries the source and status to report.
func (r extensionResolver) firstOption(f applier.Field, answers []string, how ruleAnswer) (ruleAnswer, bool) {
	clean := make([]string, 0, len(answers))
	for _, a := range answers {
		if a = strings.TrimSpace(a); a != "" {
			clean = append(clean, a)
		}
	}
	if len(clean) == 0 {
		return ruleAnswer{}, false
	}

	if f.Kind == applier.KindCombobox && len(f.Options) == 0 {
		how.value = applier.Value{Text: clean[0], Alternates: clean[1:], Source: how.source}
		return how, true
	}

	for _, a := range clean {
		if v, ok := adapt(f, a, how.source); ok {
			how.value = v
			return how, true
		}
	}

	return ruleAnswer{}, false
}

// statusFor: an answer the AI matched, or a guess, is shown to be checked.
func statusFor(source string) string {
	if source == SourceAI || source == SourceDefault {
		return FieldCheck
	}

	return FieldFilled
}

func fieldKind(ef ExtensionField) applier.FieldKind {
	switch ef.Kind {
	case "multiselect":
		return applier.KindCombobox
	case "date":
		return applier.KindText
	default:
		return applier.FieldKind(ef.Kind)
	}
}

func keyFor(rules []labelRule, label string) string {
	for _, r := range rules {
		if r.pattern.MatchString(label) {
			return r.key
		}
	}

	return ""
}

// consentQuestion: a radio or Yes/No question that asks for consent or a declaration is the user's to answer.
func consentQuestion(kind string, label string) bool {
	return kind == string(applier.KindRadio) && consentLabel.MatchString(label)
}

// yoursToTick: a single checkbox is a statement the user makes ("I certify…", "By checking this box…"), so only
// the few known to be harmless are answered; a group is left to the user when any choice reads like consent.
func yoursToTick(label string, options []string) bool {
	if len(options) <= 1 {
		return !harmlessCheckbox.MatchString(label)
	}

	return consentLabel.MatchString(label) || anyMatch(consentLabel, options)
}

func anyMatch(re *regexp.Regexp, values []string) bool {
	for _, v := range values {
		if re.MatchString(applier.NormalizeText(v)) {
			return true
		}
	}

	return false
}

// quoted is s in quotes, shortened to maxQuoted characters.
func quoted(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxQuoted {
		s = string(r[:maxQuoted]) + "…"
	}

	return `"` + s + `"`
}

package apply

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// Where a filled value came from (shown in history and the queue).
const (
	SourceProfile    = "profile"
	SourceSkillYears = "skill_years"
	SourceAnswerBank = "answer_bank"
	SourceAI         = "ai"
)

const answerKeyPrefix = "answer:"

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "you": true, "your": true, "are": true, "is": true, "do": true, "did": true,
	"have": true, "has": true, "to": true, "of": true, "for": true, "in": true, "at": true, "with": true, "and": true,
	"or": true, "please": true, "this": true, "here": true, "there": true, "company": true, "us": true, "our": true,
	"we": true, "any": true, "if": true,
}

var companyPlaceholder = regexp.MustCompile(`\s+`)

// followUp labels depend on another answer ("If yes, please describe"): only a saved answer may fill them.
var followUp = regexp.MustCompile(`^(if (yes|no|so|applicable|other|selected)\b|` +
	`please (describe|specify|explain|elaborate|provide details))`)

// mapper answers form fields: ATS field names, label rules, skill years, the answer
// bank, then (labels only) the LLM. A required field it can't answer is left missing:
// it never guesses.
type mapper struct {
	profile    entity.Profile
	answers    []entity.Answer
	skillYears map[string]float64
	variants   []string // resume role tags and the job's role category
	company    string
	fieldAI    FieldAI
	threshold  float64
}

func (m *mapper) Resolve(ctx context.Context, fields []applier.Field) applier.Resolution {
	res := applier.Resolution{Values: map[string]applier.Value{}}

	for _, f := range fields {
		if f.Kind == applier.KindFile {
			if f.Required {
				res.Missing = append(res.Missing, f)
			}
			continue
		}

		if v, ok := m.valueFor(ctx, f); ok {
			res.Values[f.Ref] = v
		} else if f.Required {
			res.Missing = append(res.Missing, f)
		}
	}

	return res
}

func (m *mapper) valueFor(ctx context.Context, f applier.Field) (applier.Value, bool) {
	if followUp.MatchString(applier.NormalizeText(f.Label)) {
		if raw, source := m.fromAnswerBank(f.Label); raw != "" {
			return adapt(f, raw, source)
		}
		return applier.Value{}, false
	}

	tries := []func() (string, string){
		func() (string, string) { return m.fromProfile(f.Key, f) },
		func() (string, string) { return m.fromProfile(keyForLabel(f.Label), f) },
		func() (string, string) { return basedInAnswer(m.profile, f.Label), SourceProfile },
		func() (string, string) { return m.fromSkillYears(f.Label) },
		func() (string, string) { return m.fromAnswerBank(f.Label) },
	}
	ai := func() (string, string) { return m.fromAI(ctx, f) }

	// a college or university field also tries the other institution, then "Other"
	institution := institutionAnswers(m.profile, f.Key)
	if institution == nil {
		institution = institutionAnswers(m.profile, keyForLabel(f.Label))
	}
	var last []func() (string, string)
	if institution != nil && (institution[0] != "" || institution[1] != "") {
		other := institution[1]
		tries = append(tries, func() (string, string) { return other, SourceProfile })
		last = append(last, func() (string, string) { return answerOther, SourceProfile })
	}

	if f.Kind == applier.KindCombobox && len(f.Options) == 0 {
		return searchValue(tries, ai, last)
	}

	for _, try := range append(append(tries, ai), last...) {
		raw, source := try()
		if raw == "" {
			continue
		}
		if v, ok := adapt(f, raw, source); ok {
			return v, true
		}
	}

	return applier.Value{}, false
}

// searchValue answers a dropdown whose options only show as you type (a long school list, a city picker): the
// first answer is typed, and the others are tried in order when it finds no option. The AI is asked only when
// nothing else answers.
func searchValue(tries []func() (string, string), ai func() (string, string), last []func() (string, string)) (applier.Value, bool) {
	var (
		value applier.Value
		seen  = map[string]bool{}
	)

	add := func(list []func() (string, string)) {
		for _, try := range list {
			raw, source := try()
			raw = strings.TrimSpace(raw)
			if raw == "" || seen[applier.NormalizeText(raw)] {
				continue
			}
			seen[applier.NormalizeText(raw)] = true
			if value.Text == "" {
				value.Text, value.Source = raw, source
			} else {
				value.Alternates = append(value.Alternates, raw)
			}
		}
	}

	add(tries)
	if value.Text == "" {
		add([]func() (string, string){ai})
	}
	add(last)

	return value, value.Text != ""
}

func (m *mapper) fromProfile(key string, f applier.Field) (string, string) {
	if key == "" || key == applier.KeyResume || key == applier.KeyCoverLetter {
		return "", ""
	}

	if v, ok := profileValue(m.profile, key, f); ok {
		return v, SourceProfile
	}

	return "", ""
}

func (m *mapper) fromSkillYears(label string) (string, string) {
	phrase := skillInLabel(label)
	if phrase == "" {
		return "", ""
	}

	found := skills.Default().Suggest(phrase, 1)
	if len(found) == 0 {
		return "", ""
	}

	years, ok := m.skillYears[strings.ToLower(found[0])]
	if !ok {
		return "", ""
	}

	return strconv.FormatFloat(years, 'f', -1, 64), SourceSkillYears
}

// fromAnswerBank finds the saved answer whose question means the same as the label.
func (m *mapper) fromAnswerBank(label string) (string, string) {
	want := questionWords(label, m.company)
	if len(want) == 0 {
		return "", ""
	}

	best, bestScore := (*entity.Answer)(nil), 0.0
	for i := range m.answers {
		a := &m.answers[i]
		score := overlap(want, questionWords(a.Question, m.company))
		if score > bestScore {
			best, bestScore = a, score
		}
	}

	if best == nil || bestScore < m.threshold {
		return "", ""
	}

	return m.answerText(*best), SourceAnswerBank
}

// fromAI asks the LLM which key fits the label (the label and key names only, no data).
// Only for required fields: an optional field nothing else can answer is left blank.
func (m *mapper) fromAI(ctx context.Context, f applier.Field) (string, string) {
	if !f.Required || m.fieldAI == nil || !m.fieldAI.CanMapFields() {
		return "", ""
	}

	keys := make([]string, 0, len(profileKeys)+len(m.answers))
	for _, k := range profileKeys {
		if v, ok := profileValue(m.profile, k, f); ok && v != "" {
			keys = append(keys, k)
		}
	}
	for _, a := range m.answers {
		if m.answerText(a) != "" {
			keys = append(keys, answerKeyPrefix+a.Key)
		}
	}

	key, err := m.fieldAI.MapField(ctx, f.Label, keys)
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "AI field mapping for %q failed: %v", f.Label, err)
		return "", ""
	}

	if answerKey, ok := strings.CutPrefix(key, answerKeyPrefix); ok {
		for _, a := range m.answers {
			if a.Key == answerKey {
				return m.answerText(a), SourceAI
			}
		}
		return "", ""
	}

	v, _ := m.fromProfile(key, f)

	return v, SourceAI
}

// answerText picks the variant for this resume or role, else the main value.
func (m *mapper) answerText(a entity.Answer) string {
	for _, tag := range m.variants {
		for name, text := range a.Variants {
			if strings.EqualFold(name, tag) && strings.TrimSpace(text) != "" {
				return text
			}
		}
	}

	return strings.TrimSpace(a.Value)
}

// adapt fits a raw answer to the field: choice fields need a matching option.
func adapt(f applier.Field, raw string, source string) (applier.Value, bool) {
	if !f.IsChoice() {
		return applier.Value{Text: raw, Source: source}, true
	}

	// a single checkbox ("I agree ...") is ticked by a yes
	if f.Kind == applier.KindCheckbox && len(f.Options) == 1 {
		if picked, ok := applier.PickOption([]string{answerYes, answerNo}, raw); ok && picked == answerYes {
			return applier.Value{Choices: []string{f.Options[0]}, Source: source}, true
		}
		return applier.Value{}, false
	}

	if f.Kind == applier.KindCheckbox {
		var choices []string
		for _, part := range strings.Split(raw, ",") {
			if o, ok := applier.PickOption(f.Options, strings.TrimSpace(part)); ok {
				choices = append(choices, o)
			}
		}
		return applier.Value{Choices: choices, Source: source}, len(choices) > 0
	}

	option, ok := applier.PickOption(f.Options, raw)

	return applier.Value{Text: option, Source: source}, ok
}

// QuestionKey is how a question is recognized again on other forms: normalized words,
// with the company's name replaced so "Why Razorpay?" and "Why Swiggy?" match.
func QuestionKey(label string, company string) string {
	return strings.Join(questionWordList(label, company), " ")
}

func questionWords(label string, company string) map[string]bool {
	set := map[string]bool{}
	for _, w := range questionWordList(label, company) {
		if !stopWords[w] {
			set[w] = true
		}
	}

	return set
}

func questionWordList(label string, company string) []string {
	norm := applier.NormalizeText(label)
	if c := applier.NormalizeText(company); c != "" {
		norm = strings.ReplaceAll(" "+norm+" ", " "+c+" ", " company ")
	}

	return strings.Fields(companyPlaceholder.ReplaceAllString(norm, " "))
}

// overlap is the share of words two questions have in common (Jaccard).
func overlap(a map[string]bool, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	common := 0
	for w := range a {
		if b[w] {
			common++
		}
	}

	return float64(common) / float64(len(a)+len(b)-common)
}

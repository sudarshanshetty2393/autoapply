package discover

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// What a posting says about a skill, and what a resume does.
const (
	NeedMust      = "MUST"
	NeedNice      = "NICE"
	NeedMentioned = "MENTIONED"

	SkillShown   = "SHOWN"
	SkillListed  = "LISTED"
	SkillMissing = "MISSING"

	MsgResumeNotFound = "resume not found"

	comparedSkills = 24  // more is a list nobody reads
	maxEvidence    = 2   // lines shown for one skill
	maxQuote       = 260 // characters quoted from a posting or a resume
	quoteLead      = 60  // … of which before the skill, when the sentence is longer
)

// Compare puts a job beside one of the user's resumes: every skill it asks for, in the posting's words, with the resume's
// own lines that show it. It only quotes what both say, so it needs no AI and can't invent anything.
func (s *discoverService) Compare(
	ctx context.Context, userId string, jobId string, resumeId string,
) (CompareResponse, httperror.AppError) {
	j, companyName, err := s.job(ctx, jobId)
	if err != nil {
		return CompareResponse{}, err
	}
	if err := s.plans.Need(ctx, userId, featureenum.JOB_COMPARE); err != nil {
		return CompareResponse{}, err
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, jobId); err != nil {
		return CompareResponse{}, err
	}
	all, err := s.readResumes(ctx, userId)
	if err != nil {
		return CompareResponse{}, err
	}
	chosen := 0
	if resumeId != "" {
		if chosen = slices.IndexFunc(all, func(r readResume) bool { return r.resumeId == resumeId }); chosen < 0 {
			return CompareResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
		}
	}

	asked, err := s.askedSkills(ctx, *j)
	if err != nil {
		return CompareResponse{}, err
	}
	r := all[chosen]
	b := s.jobBrief(ctx, *j)
	resp := CompareResponse{
		JobId: j.ID, Title: j.Title, Company: companyName, ResumeId: r.resumeId, ResumeName: r.name,
		Checks: []Check{}, Skills: []CompareSkill{}, Resumes: make([]CompareResume, 0, len(all)),
	}
	for _, c := range r.checks(b, r.score(b)) {
		if c.Key != "SKILLS" { // the table below says it skill by skill
			resp.Checks = append(resp.Checks, c)
		}
	}
	for i, other := range all {
		found := other.compare(asked)
		has := 0
		for _, sk := range found {
			if sk.Status != SkillMissing {
				has++
			}
		}
		resp.Resumes = append(resp.Resumes, CompareResume{Id: other.resumeId, Name: other.name, Has: has, Total: len(found)})
		if i == chosen {
			resp.Skills = append(resp.Skills, found...)
		}
	}

	return resp, nil
}

// readResume is a resume whose sections have been read, with its lines ready to be searched.
type readResume struct {
	person
	lines []resumeLine
}

// readResumes are the user's usable resumes that have been read, the one in use first. It refuses when there is none.
func (s *discoverService) readResumes(ctx context.Context, userId string) ([]readResume, httperror.AppError) {
	resumes, err := s.repo.ResumeRepository.GetUsableByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}
	out, unread := []readResume{}, false
	for _, r := range resumes {
		if r.CurrentVersionId == nil {
			continue
		}
		v, err := s.repo.ResumeVersionRepository.GetById(ctx, *r.CurrentVersionId, nil)
		if err != nil {
			return nil, err
		}
		if v == nil {
			continue
		}
		if v.Structured.Val == nil {
			unread = true
			continue
		}
		out = append(out, readResume{person: personOf(r, *v), lines: linesOf(v.Structured.Val.Doc)})
	}
	switch {
	case len(out) > 0:
		return out, nil
	case unread:
		return nil, httperror.NewHTTPError(httperror.CONFLICT, MsgNotRead)
	default:
		return nil, httperror.NewHTTPError(httperror.CONFLICT, MsgNeedResume)
	}
}

// askedSkills are the skills a posting asks for: the AI's must-haves, then its nice-to-haves, or without its reading the
// ones the posting names most.
func (s *discoverService) askedSkills(ctx context.Context, j entity.Job) ([]CompareSkill, httperror.AppError) {
	a, err := s.repo.JDAnalysisRepository.GetByHash(ctx, j.JdHash, nil)
	if err != nil {
		return nil, err
	}
	dict, seen, out := skills.Default(), map[string]bool{}, []CompareSkill{}
	quotes := quotesOf(j.JdText)
	add := func(list []string, need string) {
		for _, sk := range list {
			name := dict.Normalize(sk)
			key := strings.ToLower(name)
			if key == "" || seen[key] || len(out) == comparedSkills {
				continue
			}
			seen[key] = true
			out = append(out, CompareSkill{Skill: name, Need: need, JobSays: quoteFor(quotes, name)})
		}
	}
	if a != nil {
		add(a.MustHaveSkills, NeedMust)
		add(a.NiceToHaveSkills, NeedNice)
	}
	if len(out) == 0 {
		add(s.jobBrief(ctx, j).Skills, NeedMentioned)
	}

	return out, nil
}

// compare finds each asked skill in the resume.
func (r readResume) compare(asked []CompareSkill) []CompareSkill {
	out := make([]CompareSkill, len(asked))
	for i, a := range asked {
		a.Evidence, a.Status = []Evidence{}, SkillMissing
		if r.have[strings.ToLower(a.Skill)] {
			a.Status = SkillListed
		}
		// weaker than a line naming the skill: one that only implies it, then a project's bare list of tools
		var through, tools []Evidence
		for _, l := range r.lines {
			ok, by := l.shows(a.Skill)
			switch {
			case !ok:
			case !l.work:
				if a.Status == SkillMissing {
					a.Status = SkillListed
				}
			case l.tools:
				tools = append(tools, Evidence{Text: clipAround(l.text, a.Skill), Where: l.where, Through: by})
			case by == "":
				a.Evidence = append(a.Evidence, Evidence{Text: clipAround(l.text, a.Skill), Where: l.where})
			default:
				through = append(through, Evidence{Text: clipAround(l.text, by), Where: l.where, Through: by})
			}
		}
		for _, weaker := range [][]Evidence{through, tools} {
			if len(a.Evidence) == 0 {
				a.Evidence = append(a.Evidence, weaker...)
			}
		}
		if len(a.Evidence) > 0 {
			a.Status = SkillShown
			a.Evidence = a.Evidence[:min(len(a.Evidence), maxEvidence)]
		}
		out[i] = a
	}

	return out
}

// resumeLine is one line of a resume with the skills it names. Only work lines (a job, project, certificate or
// achievement) show a skill in use; the summary and the skills list just name it.
type resumeLine struct {
	text   string
	where  string
	work   bool
	tools  bool // a project's list of tools, not a sentence
	skills []string
}

// shows says whether the line names the skill, or another that can't be used without it (by).
func (l resumeLine) shows(skill string) (ok bool, by string) {
	if slices.Contains(l.skills, skill) || skills.Mentions(l.text, skill) {
		return true, ""
	}
	for _, s := range l.skills {
		if slices.Contains(skills.Implied(s), skill) {
			return true, s
		}
	}

	return false, ""
}

func linesOf(doc resumedoc.Doc) []resumeLine {
	d, dict, out := doc.Plain(), skills.Default(), []resumeLine{}
	add := func(where string, work bool, texts ...string) {
		for _, t := range texts {
			if t = strings.Join(strings.Fields(t), " "); t != "" {
				out = append(out, resumeLine{text: t, where: where, work: work, skills: dict.Suggest(t, 0)})
			}
		}
	}
	for _, r := range d.Experience {
		add(joinNonEmpty(r.Title, r.Company), true, r.Bullets...)
	}
	for _, p := range d.Projects {
		where := joinNonEmpty("Project", p.Name)
		add(where, true, p.Bullets...)
		before := len(out)
		add(where, true, strings.Join(p.Tech, ", "))
		for i := before; i < len(out); i++ {
			out[i].tools = true
		}
	}
	add("Certifications", true, d.Certifications...)
	add("Achievements", true, d.Achievements...)
	for _, e := range d.Extra {
		add(e.Title, true, append(slices.Clone(e.Text), e.Items...)...)
	}
	add("Summary", false, d.Summary)
	add("Skills", false, d.Skills...)

	return out
}

func joinNonEmpty(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return strings.TrimSpace(p) == "" }), ", ")
}

// quote is one sentence of a posting with the skills it names.
type quote struct {
	text   string
	skills []string
}

var sentenceEnd = regexp.MustCompile(`([.!?;])\s+`)

func quotesOf(jd string) []quote {
	dict, out := skills.Default(), []quote{}
	for _, l := range strings.Split(sentenceEnd.ReplaceAllString(jd, "$1\n"), "\n") {
		if l = strings.Trim(strings.Join(strings.Fields(l), " "), "•·*-– "); l != "" {
			out = append(out, quote{text: l, skills: dict.Suggest(l, 0)})
		}
	}

	return out
}

// quoteFor is the posting's sentence about a skill. A sentence says more than a bare word in a list of tags, so the first
// with a few words wins.
func quoteFor(quotes []quote, skill string) string {
	first := ""
	for _, q := range quotes {
		if !slices.Contains(q.skills, skill) && !skills.Mentions(q.text, skill) {
			continue
		}
		if len(strings.Fields(q.text)) > 3 { //nolint:mnd // a sentence, not a tag
			return clipAround(q.text, skill)
		}
		if first == "" {
			first = q.text
		}
	}

	return clipAround(first, skill)
}

// clipAround shortens a long line to the part that names the skill.
func clipAround(text string, skill string) string {
	r := []rune(text)
	if len(r) <= maxQuote {
		return text
	}
	from := 0
	if at := strings.Index(strings.ToLower(text), strings.ToLower(skill)); at > 0 && at < len(text) {
		from = max(0, len([]rune(text[:at]))-quoteLead)
	}
	from = min(from, len(r)-maxQuote)
	out := strings.TrimSpace(string(r[from : from+maxQuote]))
	if from > 0 {
		out = "…" + out
	}
	if from+maxQuote < len(r) {
		out += "…"
	}

	return out
}

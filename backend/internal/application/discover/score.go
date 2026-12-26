package discover

import (
	"math"
	"slices"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// The quick score: how well a resume suits a job by what both say, worked out in memory for every job on the page.
// It needs no AI; the AI review (on request) reads both in full.
const (
	weightTitle      = 35
	weightSkills     = 45
	weightExperience = 20

	fullSkills   = 0.7 // naming 70% of a job's skills counts as full marks: postings list more than anyone has
	scoredSkills = 12  // the skills a job mentions most; the rest are passing mentions
	unknownPart  = 0.5 // a part the job says nothing about
	relatedTitle = 0.7
	anySoftware  = 0.85 // "Software Engineer" for a software resume
	farFromLevel = 0.34 // an experience fit under this is a job for someone else…
	farCap       = 40   // …so its score stays below "fair"

	strongFrom = 75
	goodFrom   = 60
	fairFrom   = 45
	percent    = 100
)

// Fit labels.
const (
	Strong = "STRONG"
	Good   = "GOOD"
	Fair   = "FAIR"
	Low    = "LOW"
)

// person is what scoring needs of the user's resume.
type person struct {
	resumeId  string
	versionId string
	name      string // the resume's
	kinds     map[string]bool
	have      map[string]bool // skills, with the ones they imply, lower case
	years     *float64
}

func newPerson(roleTags []string, focusRole string, resumeSkills []string, years *float64) person {
	dict := skills.Default()
	norm := make([]string, 0, len(resumeSkills))
	for _, s := range resumeSkills {
		norm = append(norm, dict.Normalize(s))
	}
	p := person{kinds: matching.ResumeCategories(roleTags, focusRole), have: map[string]bool{}, years: years}
	for _, s := range skills.WithImplied(norm) {
		p.have[strings.ToLower(s)] = true
	}

	return p
}

// Check is one part of a score, for the job page.
type Check struct {
	Key   string `json:"key"` // TITLE, SKILLS or EXPERIENCE
	Score int    `json:"score"`
	Note  string `json:"note"`
}

type score struct {
	total      int
	title      float64
	skills     float64
	experience float64
	have       []string
	missing    []string
}

func (p person) score(j repository.JobBrief) score {
	s := score{title: p.titleFit(j), experience: p.experienceFit(j), skills: unknownPart, have: []string{}, missing: []string{}}

	asked := []string(j.MustSkills)
	if len(asked) == 0 {
		asked = j.Skills
	}
	if len(asked) > scoredSkills {
		asked = asked[:scoredSkills]
	}
	dict := skills.Default()
	for _, sk := range asked {
		if p.have[strings.ToLower(dict.Normalize(sk))] {
			s.have = append(s.have, sk)
		} else {
			s.missing = append(s.missing, sk)
		}
	}
	if len(asked) > 0 {
		s.skills = math.Min(1, float64(len(s.have))/float64(len(asked))/fullSkills)
	}

	s.total = int(math.Round(weightTitle*s.title + weightSkills*s.skills + weightExperience*s.experience))
	if s.experience < farFromLevel {
		s.total = min(s.total, farCap)
	}

	return s
}

func (p person) titleFit(j repository.JobBrief) float64 {
	if len(p.kinds) == 0 {
		return unknownPart
	}
	best := 0.0
	for _, k := range j.Kinds {
		if p.kinds[k] {
			return 1
		}
		for mine := range p.kinds {
			if jobcategoryenum.AreRelated(mine, k) {
				best = relatedTitle
			}
		}
	}
	if len(j.Kinds) > 0 {
		return best
	}
	if j.Software {
		for mine := range p.kinds {
			if slices.Contains(softwareKinds, mine) {
				return anySoftware
			}
		}
		return 0
	}

	return unknownPart
}

// softwareKinds are the kinds of work a plain "Software Engineer" title can mean.
var softwareKinds = []string{
	string(jobcategoryenum.BACKEND), string(jobcategoryenum.FRONTEND), string(jobcategoryenum.FULL_STACK),
	string(jobcategoryenum.MOBILE), string(jobcategoryenum.DEVOPS), string(jobcategoryenum.DATA), string(jobcategoryenum.ML),
}

// experienceFit uses the years the job states, and its title's level where it states none.
func (p person) experienceFit(j repository.JobBrief) float64 {
	level := jobtitle.Level(j.Level)
	if fit, ok := matching.ExperienceFit(p.years, j.ExpMin, j.ExpMax); ok {
		// "2+ years" on a manager's posting is years of managing; on a senior one it is still a stretch
		if !slices.Contains(experiencebandenum.ForYears(*p.years).Levels(true), level) {
			switch level {
			case jobtitle.MANAGER, jobtitle.STAFF:
				return 0
			case jobtitle.SENIOR:
				return math.Min(fit, unknownPart)
			}
		}
		return fit
	}
	if p.years == nil || level == jobtitle.UNKNOWN || level == "" {
		return unknownPart
	}
	if slices.Contains(experiencebandenum.ForYears(*p.years).Levels(true), level) {
		return 1
	}
	if level == jobtitle.MID && *p.years < 1 || level == jobtitle.JUNIOR {
		return unknownPart
	}

	return 0
}

func label(total int) string {
	switch {
	case total >= strongFrom:
		return Strong
	case total >= goodFrom:
		return Good
	case total >= fairFrom:
		return Fair
	default:
		return Low
	}
}

// withReview blends in the AI's review, as matches do: it read both in full, the quick score didn't.
func (s score) withReview(review int, weight float64) score {
	s.total = int(math.Round(float64(s.total)*(1-weight) + float64(review)*weight))

	return s
}

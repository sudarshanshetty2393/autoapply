package company

import (
	"context"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

// maxJobSkills: the skills kept of a job, most mentioned first; the tail is passing mentions.
const maxJobSkills = 20

// ReadFacts reads what the Find jobs page filters and scores by from the posting itself, without AI: the kinds of
// work and level its title names, where it is, the years it asks for and the skills it mentions.
func ReadFacts(j entity.Job) entity.JobFacts {
	title := jobtitle.Read(j.Title)
	mode := ""
	if j.WorkMode != nil {
		mode = *j.WorkMode
	}
	where := place.Read(j.Locations, mode)

	f := entity.JobFacts{
		Kinds: []string{}, Level: string(title.Level), Software: title.Software, Cities: where.Cities,
		Skills: skills.Default().Suggest(j.Title+"\n"+j.JdText, maxJobSkills), FactsRead: true,
	}
	for _, k := range title.Kinds {
		f.Kinds = append(f.Kinds, string(k))
	}
	if f.Cities == nil {
		f.Cities = []string{}
	}
	switch where.RemoteFromIndia() {
	case place.Yes:
		f.InIndia = true
	case place.Unknown:
		f.InIndia = where.InIndia() || where.Remote && place.RemoteFromIndiaText(j.JdText) == place.Yes
	default:
		f.InIndia = where.InIndia()
	}
	asked := j.ExperienceText
	if asked == nil {
		asked = ExperienceIn(j.JdText)
	}
	if asked != nil {
		f.ExpMin, f.ExpMax = llm.ParseExperience(*asked)
	}

	return f
}

// ExperienceIn is the years of experience a description asks for, as it says it; nil when it doesn't.
func ExperienceIn(text string) *string {
	if found := source.FindExperience(text); found != "" {
		return &found
	}

	return nil
}

// ReadMissingFacts reads the facts of open jobs stored before facts were kept (or added by a new version), a batch at
// a time. It returns how many it read.
func (s *companyService) ReadMissingFacts(ctx context.Context) (int, httperror.AppError) {
	read := 0
	for ctx.Err() == nil {
		jobs, err := s.jobRepo.GetWithoutFacts(ctx, s.settings.FactsBatch, nil)
		if err != nil {
			return read, err
		}
		if len(jobs) == 0 {
			break
		}
		for i := range jobs {
			jobs[i].JobFacts = ReadFacts(jobs[i])
		}
		if err := s.jobRepo.SaveFacts(ctx, jobs, nil); err != nil {
			return read, err
		}
		read += len(jobs)
	}
	if read > 0 {
		logger.GetLogger().InfoCtx(ctx, "read the facts of %d jobs", read)
	}

	return read, nil
}

package matching

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/jobtitle"
)

// levelNames say a title level in a skip reason: "senior title (your experience: Fresher)".
var levelNames = map[jobtitle.Level]string{
	jobtitle.INTERN: "an internship", jobtitle.JUNIOR: "an entry-level", jobtitle.MID: "a mid-level",
	jobtitle.SENIOR: "a senior", jobtitle.STAFF: "a lead / staff", jobtitle.MANAGER: "a manager-level",
	jobtitle.UNKNOWN: "a",
}

var bandNames = map[experiencebandenum.ExperienceBand]string{
	experiencebandenum.FRESHER: "Fresher (0–1 years)", experiencebandenum.JUNIOR: "1–3 years",
	experiencebandenum.MID: "3–6 years", experiencebandenum.SENIOR: "6+ years",
}

// allowedLevels are the title levels a search sees: its band's, or every band's its years range touches when the
// range was set by hand.
func allowedLevels(p entity.SearchProfile) []jobtitle.Level {
	if p.ExperienceBand != nil {
		return p.ExperienceBand.Levels(p.IncludeInternships)
	}

	levels := []jobtitle.Level{}
	for _, b := range experiencebandenum.Ordered {
		// bands share their edge years (1-3, 3-6): a range ending at 3 means the 1-3 band, not 3-6
		lo, hi := b.Years()
		if (lo < p.ExperienceMaxYears && hi > p.ExperienceMinYears) || (lo <= p.ExperienceMinYears && p.ExperienceMinYears < hi) {
			for _, l := range b.Levels(p.IncludeInternships) {
				if !slices.Contains(levels, l) {
					levels = append(levels, l)
				}
			}
		}
	}

	return levels
}

func experienceLabel(p entity.SearchProfile) string {
	if p.ExperienceBand != nil {
		return bandNames[*p.ExperienceBand]
	}

	return fmt.Sprintf("%d–%d years", p.ExperienceMinYears, p.ExperienceMaxYears)
}

// kindWanted: the title names a kind of work the search picked (or one Related to it), or it is a generic software
// title and the search picked some software work.
func kindWanted(t jobtitle.Title, wanted []string) bool {
	for _, k := range t.Kinds {
		for _, w := range wanted {
			if string(k) == w || jobcategoryenum.AreRelated(string(k), w) {
				return true
			}
		}
	}
	if t.Software {
		for _, w := range wanted {
			if slices.Contains(jobcategoryenum.Software, jobcategoryenum.JobCategory(w)) {
				return true
			}
		}
	}

	return false
}

func kindNames(t jobtitle.Title) string {
	names := make([]string, 0, len(t.Kinds))
	for _, k := range t.Kinds {
		names = append(names, categoryName(string(k)))
	}
	if len(names) == 0 {
		return "software"
	}

	return strings.Join(names, " / ")
}

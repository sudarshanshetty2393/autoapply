package plan

import (
	"fmt"
	"strconv"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
)

const (
	MsgUserNotFound = "user not found"
	MsgTooManyDays  = "a plan can be given for at most %d days"
	MsgOpenFirst    = "Open this job first."
	MsgOpenMatch    = "Open this match first."
	MsgDayFull      = "you've opened %d jobs today, the most there can be in a day; more tomorrow"
)

// names of the features inside a sentence.
var names = map[featureenum.Feature]string{
	featureenum.JOB_VIEWS:       "job views",
	featureenum.MATCH_VIEWS:     "match views",
	featureenum.TAILORING:       "tailored resumes",
	featureenum.MESSAGES:        "referral messages and cover letters",
	featureenum.AI_REVIEWS:      "AI reviews",
	featureenum.JOB_CHECKS:      "job checks",
	featureenum.REWORDING:       "AI rewordings",
	featureenum.RESUMES:         "resumes",
	featureenum.WRITTEN_RESUMES: "written resumes",
	featureenum.SEARCHES:        "searches",
	featureenum.FOLLOWS:         "following companies",
	featureenum.EXTENSION:       "the browser extension",
	featureenum.JOB_REVIEW:      "having the AI read a job against your resume",
	featureenum.REFERRALS:       "the referral card",
	featureenum.SKIPPED_JOBS:    "the list of skipped jobs",
	featureenum.ALERT_DETAILS:   "job names in alerts",
	featureenum.TEX_FILE:        "the Overleaf file",
	featureenum.JOB_COMPARE:     "comparing a job with your resume",
	featureenum.ADD_COMPANY:     "adding a company",
}

// singular is for a plan with room for one.
var singular = map[featureenum.Feature]string{
	featureenum.RESUMES: "resume", featureenum.WRITTEN_RESUMES: "written resume", featureenum.SEARCHES: "search",
}

func amount(limit int, name string) string {
	if limit == NoLimit {
		return "no limit"
	}

	return fmt.Sprintf("%d %s", limit, name)
}

// lockedText says which plan has a feature the user's doesn't.
func (a Access) lockedText(f featureenum.Feature) string {
	next, _ := a.Next(f)
	if next == "" {
		next = planenum.PRO
	}

	return fmt.Sprintf("Your plan doesn't include %s. %s does.", names[f], next.Label())
}

// UsedUpText says that a period's credits are gone, what the next plan gives and when they refill.
func (a Access) UsedUpText(f featureenum.Feature) string {
	text := fmt.Sprintf("You've used all %s of this period. They refill on %s.",
		amount(a.Limit(f), names[f]), a.RefillsAt.Format("2 January"))
	if next, limit := a.Next(f); next != "" {
		text += fmt.Sprintf(" %s gives %s.", next.Label(), perPeriod(limit))
	}

	return text
}

func roomFor(limit int) string {
	if limit == NoLimit {
		return "any number"
	}

	return strconv.Itoa(limit)
}

func perPeriod(limit int) string {
	if limit == NoLimit {
		return "you all of them"
	}

	return fmt.Sprintf("%d a month", limit)
}

// FullText says that the user has as many as their plan holds.
func (a Access) FullText(f featureenum.Feature) string {
	name := names[f]
	switch {
	case f == featureenum.FOLLOWS:
		name = "followed companies"
	case a.Limit(f) == 1:
		name = singular[f]
	}
	text := fmt.Sprintf("Your plan has room for %s.", amount(a.Limit(f), name))
	if next, limit := a.Next(f); next != "" {
		return text + fmt.Sprintf(" Remove one first, or get room for %s with %s.", roomFor(limit), next.Label())
	}

	return text + " Remove one first."
}

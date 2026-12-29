package discover

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/referralstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

const (
	MsgNoReferral    = "ask for a referral first"
	MsgPersonGone    = "that person isn't in this list any more"
	MsgRewritesUsed  = "the AI has written these as often as it can for this job; edit them yourself"
	MsgSearchesSpent = "we can't look for more people today; try again tomorrow"

	india = "India"
)

// whyAsk is what is said about each kind of person.
var whyAsk = map[string]string{
	llm.PersonTeam:      "Does the kind of work this job is about",
	llm.PersonRecruiter: "Hires for the company",
	llm.PersonManager:   "Leads people there, and may know the team",
	llm.PersonOther:     "Works there",
}

// firstToAsk is the best mix to show first: teammates can refer, a recruiter owns the opening, a manager knows the team.
var firstToAsk = []string{llm.PersonTeam, llm.PersonRecruiter, llm.PersonTeam, llm.PersonManager}

// AskReferral finds people at the company for the user to ask and writes what to send them. It uses one referral credit
// when it finds enough people; asked again, it gives the same people back for nothing. The user sends the texts themselves.
func (s *discoverService) AskReferral(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError) {
	w, err := s.writing(ctx, userId, jobId)
	if err != nil {
		return ReferralResponse{}, err
	}
	if w.job.Status != jobstatusenum.OPEN {
		return ReferralResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgJobClosed)
	}
	before, err := s.repo.ReferralRepository.Get(ctx, userId, jobId, nil)
	if err != nil {
		return ReferralResponse{}, err
	}
	if before != nil && s.enough(*before) {
		return s.referral(before), nil
	}
	if err := s.plans.Need(ctx, userId, featureenum.REFERRALS); err != nil {
		return ReferralResponse{}, err
	}
	found, search, err := s.peopleKnown(ctx, w.job)
	if err != nil {
		return ReferralResponse{}, err
	}
	if err := s.plans.Take(ctx, userId, featureenum.REFERRALS, jobId, nil); err != nil {
		return ReferralResponse{}, err
	}

	ask := entity.ReferralAsk{UserId: userId, JobId: jobId}
	if before != nil {
		ask = *before
	}
	// the search and the two texts don't need each other: together they take as long as the slowest
	var (
		wg        sync.WaitGroup
		searchErr error
		textsErr  error
	)
	if search {
		wg.Go(func() { found, searchErr = s.ai.FindPeople(ctx, s.peopleRequest(w)) })
	}
	if ask.Message == "" {
		wg.Go(func() { ask.Message, ask.Note, textsErr = s.referralTexts(ctx, w) })
	}
	wg.Wait()

	if textsErr != nil {
		logger.GetLogger().WarnCtx(ctx, "referral texts for job %s failed: %v", jobId, textsErr)
		s.plans.GiveBack(ctx, userId, featureenum.REFERRALS, jobId)
		return ReferralResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}
	switch {
	case searchErr != nil: // the texts and the LinkedIn searches still help; asking again looks again
		found = nil
		logger.GetLogger().WarnCtx(ctx, "finding people at %s failed: %v", w.company, searchErr)
	case search:
		if err := s.repo.ReferralRepository.SaveSearch(ctx, entity.PeopleSearch{
			CompanyId: w.job.CompanyId, Kind: searchKind(w.job), People: people(found), SearchedAt: s.now(),
		}, nil); err != nil {
			logger.GetLogger().WarnCtx(ctx, "people found at %s were not kept: %s", w.company, err.Message)
		}
	}

	ask.People = people(s.toAsk(found, s.resumes.Contact(ctx, userId).Name))
	if !s.enough(ask) {
		s.plans.GiveBack(ctx, userId, featureenum.REFERRALS, jobId)
	}
	ask.UpdatedAt = s.now()
	if err := s.repo.ReferralRepository.Save(ctx, &ask, nil); err != nil {
		if s.enough(ask) {
			s.plans.GiveBack(ctx, userId, featureenum.REFERRALS, jobId)
		}
		return ReferralResponse{}, err
	}
	logger.GetLogger().InfoCtx(ctx, "referral for job %s: %d people at %s, searched %v", jobId, len(ask.People.Val.List), w.company, search)

	return s.referral(&ask), nil
}

// RewriteReferral has the AI write both texts again.
func (s *discoverService) RewriteReferral(ctx context.Context, userId string, jobId string) (ReferralResponse, httperror.AppError) {
	if err := s.plans.Need(ctx, userId, featureenum.REFERRALS); err != nil {
		return ReferralResponse{}, err
	}
	w, err := s.writing(ctx, userId, jobId)
	if err != nil {
		return ReferralResponse{}, err
	}
	// counted first, so clicks at the same moment can't write more than allowed
	count := func(by int) httperror.AppError {
		_, err := s.changeReferral(ctx, userId, jobId, func(a *entity.ReferralAsk) httperror.AppError {
			if by > 0 && a.Rewrites >= s.settings.Referral.Rewrites {
				return httperror.NewHTTPError(httperror.CONFLICT, MsgRewritesUsed)
			}
			a.Rewrites += by
			return nil
		})
		return err
	}
	if err := count(1); err != nil {
		return ReferralResponse{}, err
	}
	message, note, aiErr := s.referralTexts(ctx, w)
	if aiErr != nil {
		logger.GetLogger().WarnCtx(ctx, "rewriting the referral for job %s failed: %v", jobId, aiErr)
		if err := count(-1); err != nil {
			logger.GetLogger().WarnCtx(ctx, "a failed rewrite for job %s stayed counted: %s", jobId, err.Message)
		}
		return ReferralResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgAIBusy)
	}

	return s.changeReferral(ctx, userId, jobId, func(a *entity.ReferralAsk) httperror.AppError {
		a.Message, a.Note = message, note
		return nil
	})
}

// EditReferral keeps the user's own wording.
func (s *discoverService) EditReferral(
	ctx context.Context, userId string, jobId string, req ReferralTexts,
) (ReferralResponse, httperror.AppError) {
	return s.changeReferral(ctx, userId, jobId, func(a *entity.ReferralAsk) httperror.AppError {
		a.Message, a.Note = strings.TrimSpace(req.Message), strings.TrimSpace(req.Note)
		return nil
	})
}

// MarkPerson keeps how far the user is with one person; WRONG hides them and the next one found takes their place.
func (s *discoverService) MarkPerson(
	ctx context.Context, userId string, jobId string, req MarkPersonRequest,
) (ReferralResponse, httperror.AppError) {
	return s.changeReferral(ctx, userId, jobId, func(a *entity.ReferralAsk) httperror.AppError {
		if a.People.Val != nil {
			for i, p := range a.People.Val.List {
				if p.Id == req.PersonId {
					now := s.now()
					a.People.Val.List[i].Status, a.People.Val.List[i].StatusAt = referralstatusenum.ReferralStatus(req.Status), &now
					return nil
				}
			}
		}
		return httperror.NewHTTPError(httperror.NOT_FOUND, MsgPersonGone)
	})
}

func (s *discoverService) changeReferral(
	ctx context.Context, userId string, jobId string, edit func(*entity.ReferralAsk) httperror.AppError,
) (ReferralResponse, httperror.AppError) {
	ask, err := s.repo.ReferralRepository.Change(ctx, userId, jobId, func(a *entity.ReferralAsk) httperror.AppError {
		a.UpdatedAt = s.now()
		return edit(a)
	}, nil)
	if err != nil {
		return ReferralResponse{}, err
	}
	if ask == nil {
		return ReferralResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoReferral)
	}

	return s.referral(ask), nil
}

// peopleKnown is what a recent search at the company found, and whether to search (again).
func (s *discoverService) peopleKnown(ctx context.Context, j *entity.Job) ([]llm.Person, bool, httperror.AppError) {
	last, err := s.repo.ReferralRepository.Search(ctx, j.CompanyId, searchKind(j), nil)
	if err != nil {
		return nil, false, err
	}
	if last != nil && last.People.Val != nil {
		keep := s.settings.Referral.Keep
		if len(last.People.Val.List) < s.settings.Referral.MinPeople {
			keep = s.settings.Referral.Retry
		}
		if s.now().Sub(last.SearchedAt) < keep {
			out := []llm.Person{}
			for _, p := range last.People.Val.List {
				out = append(out, llm.Person{URL: p.URL, Name: p.Name, Role: p.Role, Kind: p.Kind})
			}
			return out, false, nil
		}
	}
	if !s.ai.CanFindPeople() {
		return nil, false, nil
	}
	n, err := s.repo.ReferralRepository.SearchesSince(ctx, s.now().Add(-hoursPerDay*hour), nil)
	if err != nil {
		return nil, false, err
	}
	if n >= int64(s.settings.Referral.MaxSearchesPerDay) {
		logger.GetLogger().WarnCtx(ctx, "%d people searches in a day: no more until tomorrow", n)
		return nil, false, httperror.NewHTTPError(httperror.TOO_MANY_REQUESTS, MsgSearchesSpent)
	}

	return nil, true, nil
}

func (s *discoverService) peopleRequest(w writing) llm.PeopleRequest {
	place := india
	if !w.job.InIndia {
		place = strings.Join(w.job.Locations, ", ")
	}

	return llm.PeopleRequest{Company: w.company, JobTitle: w.job.Title, Place: place, Searches: s.settings.Referral.SearchesPerAsk}
}

// searchKind is what a search is shared by: the kind of work, apart for jobs outside India.
func searchKind(j *entity.Job) string {
	kind := "ANY"
	if len(j.Kinds) > 0 {
		kind = j.Kinds[0]
	}
	if !j.InIndia {
		kind += ":ABROAD"
	}

	return kind
}

// hidden says whether the person asked not to be shown; checked again whenever a list is sent, for lists made before.
func (s *discoverService) hidden(url string) bool {
	return slices.Contains(s.settings.Referral.Hidden, strings.ToLower(path.Base(url)))
}

// toAsk orders the people found, best mix first, without the user and anyone who asked not to be shown.
func (s *discoverService) toAsk(found []llm.Person, me string) []llm.Person {
	left := slices.DeleteFunc(slices.Clone(found), func(p llm.Person) bool {
		return strings.EqualFold(p.Name, strings.TrimSpace(me)) || s.hidden(p.URL)
	})
	out := []llm.Person{}
	take := func(kind string) {
		if i := slices.IndexFunc(left, func(p llm.Person) bool { return p.Kind == kind }); i >= 0 {
			out = append(out, left[i])
			left = slices.Delete(left, i, i+1)
		}
	}
	for _, kind := range firstToAsk {
		take(kind)
	}

	return append(out, left...)
}

func people(list []llm.Person) entity.JSON[entity.ReferralPeople] {
	out := make([]entity.ReferralPerson, 0, len(list))
	for _, p := range list {
		out = append(out, entity.ReferralPerson{
			Id: path.Base(p.URL), URL: p.URL, Name: p.Name, Role: p.Role, Kind: p.Kind, Status: referralstatusenum.NOT_ASKED,
		})
	}

	return entity.JSON[entity.ReferralPeople]{Val: &entity.ReferralPeople{List: out}}
}

// enough says whether so many people were found that the ask used a credit.
func (s *discoverService) enough(a entity.ReferralAsk) bool {
	return a.People.Val != nil && len(a.People.Val.List) >= s.settings.Referral.MinPeople
}

func (s *discoverService) referral(a *entity.ReferralAsk) ReferralResponse {
	resp := ReferralResponse{
		People: []ReferralPerson{}, Message: a.Message, Note: a.Note, Enough: s.enough(*a),
		RewritesLeft: max(0, s.settings.Referral.Rewrites-a.Rewrites),
	}
	if a.People.Val == nil {
		return resp
	}
	for _, p := range a.People.Val.List {
		if p.Status == referralstatusenum.WRONG || s.hidden(p.URL) || len(resp.People) >= s.settings.Referral.ShowPeople {
			continue
		}
		first, _, _ := strings.Cut(p.Name, " ")
		resp.People = append(resp.People, ReferralPerson{
			Id: p.Id, URL: p.URL, Name: p.Name, FirstName: first, Role: p.Role, Why: whyAsk[p.Kind], Status: p.Status, StatusAt: p.StatusAt,
		})
	}

	return resp
}

// referralTexts writes the message and the short note, both checked against the resume.
func (s *discoverService) referralTexts(ctx context.Context, w writing) (string, string, error) {
	var (
		wg               sync.WaitGroup
		message, note    string
		cut              []string
		messageErr, nErr error
	)
	wg.Go(func() { message, _, messageErr = s.write(ctx, w, llm.DraftReferral) })
	wg.Go(func() { note, cut, nErr = s.write(ctx, w, llm.DraftNote) })
	wg.Wait()
	if messageErr != nil {
		return "", "", messageErr
	}
	switch {
	case errors.Is(nErr, errNothingLeft), nErr == nil && len(cut) > 0: // two short sentences: with one gone it says too little
		note = plainNote(w.job.Title, w.company)
	case nErr != nil:
		return "", "", nErr
	}

	return message + "\n\nThe role: " + w.job.ApplyURL + signed(w.contact, false), note, nil
}

// plainNote claims nothing about the user, so it needs no check. A long title is left out.
func plainNote(title string, company string) string {
	const ask = " and think I could be a good fit. Would you be open to referring me?"
	note := "I'm applying for the " + title + " role at " + company + ask
	if len([]rune(note)) > llm.NoteMax {
		note = "I'm applying for a role at " + company + ask
	}

	return note
}

func signed(me resumedoc.Contact, details bool) string {
	out := "\n\nThank you,\n" + me.Name
	if details {
		for _, p := range []string{me.Email, me.Phone} {
			if p != "" {
				out += "\n" + p
			}
		}
	}

	return out
}

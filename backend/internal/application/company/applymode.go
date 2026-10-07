package company

import (
	"context"
	"slices"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/detectstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const msgDetectFailed = "couldn't open the careers page to find its job board; check the link"

// DetectCompany opens a new company's careers page to find its job board, decides whether the bot can apply
// there (AUTO) or the user applies by hand (MANUAL: no form handler, or a sign-in wall), then queues the first crawl.
func (s *companyService) DetectCompany(ctx context.Context, id string, finalAttempt bool) httperror.AppError {
	log := logger.GetLogger()

	company, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if company.DetectStatus == detectstatusenum.DONE {
		return nil
	}

	detectCtx, cancel := context.WithTimeout(ctx, s.settings.DetectTimeout)
	defer cancel()

	d, detectErr := s.registry.Detect(detectCtx, company.CareersURL)
	if detectErr != nil {
		log.WarnCtx(ctx, "could not read careers page %s of %s: %v", company.CareersURL, company.Name, detectErr)
		if !finalAttempt {
			return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, msgDetectFailed)
		}

		failed := msgDetectFailed
		company.DetectStatus, company.LastError = detectstatusenum.FAILED, &failed
		_, err := s.companyRepo.Save(ctx, company, nil)
		return err
	}

	company.ATS, company.DetectStatus = d.ATS, detectstatusenum.DONE
	if d.BoardToken != "" {
		token := d.BoardToken
		company.BoardToken = &token
	}

	saved, err := s.companyRepo.Save(ctx, company, nil)
	if err != nil {
		return err
	}

	mode, reason := s.modeFor(saved.ATS, d.SignIn)
	if err := s.companyRepo.SetApplyMode(ctx, saved.ID, mode, reason, nil); err != nil {
		return err
	}

	log.InfoCtx(ctx, "company %s uses %s (sign-in wall: %t); apply mode %s", saved.Name, saved.ATS, d.SignIn, mode)

	if crawlable(saved) {
		return s.QueueCrawl(ctx, saved.ID)
	}

	return nil
}

// modeFor: MANUAL when applying there needs a login, or when the bot has no form handler for the job board.
func (s *companyService) modeFor(
	ats atsenum.ATS, signIn bool,
) (companyapplymodeenum.CompanyApplyMode, *applymodereasonenum.ApplyModeReason) {
	switch {
	case signIn:
		reason := applymodereasonenum.LOGIN_REQUIRED
		return companyapplymodeenum.MANUAL, &reason
	case s.handlers == nil || !s.handlers.HasHandler(ats):
		reason := applymodereasonenum.NO_HANDLER
		return companyapplymodeenum.MANUAL, &reason
	default:
		return companyapplymodeenum.AUTO, nil
	}
}

// RecheckApplyModes: companies MANUAL only for want of a form handler go back to AUTO once one exists,
// and AUTO companies on a board without one become MANUAL. Other MANUAL reasons (sign-in, repeated
// blocks, an admin's choice) are left alone.
func (s *companyService) RecheckApplyModes(ctx context.Context) (RecheckResult, httperror.AppError) {
	companies, err := s.companyRepo.GetAllDetected(ctx, nil)
	if err != nil {
		return RecheckResult{}, err
	}

	var result RecheckResult
	noHandler := applymodereasonenum.NO_HANDLER

	for _, c := range companies {
		has := s.handlers != nil && s.handlers.HasHandler(c.ATS)

		switch {
		case c.ApplyMode == companyapplymodeenum.MANUAL && c.ApplyModeReason != nil && *c.ApplyModeReason == noHandler && has:
			if err := s.companyRepo.SetApplyMode(ctx, c.ID, companyapplymodeenum.AUTO, nil, nil); err != nil {
				return result, err
			}
			result.ToAuto++
		case c.ApplyMode != companyapplymodeenum.MANUAL && !has:
			if err := s.companyRepo.SetApplyMode(ctx, c.ID, companyapplymodeenum.MANUAL, &noHandler, nil); err != nil {
				return result, err
			}
			result.ToManual++
		}
	}

	if result.ToAuto+result.ToManual > 0 {
		logger.GetLogger().InfoCtx(ctx, "apply-mode recheck: %d companies back to AUTO, %d to MANUAL", result.ToAuto, result.ToManual)
	}

	return result, nil
}

// SetMyApplyMode stores your own apply mode for a company (empty clears it). Only your applications change.
func (s *companyService) SetMyApplyMode(
	ctx context.Context, userId string, id string, req SetApplyModeRequest,
) (CompanyResponse, httperror.AppError) {
	company, err := s.get(ctx, id)
	if err != nil {
		return CompanyResponse{}, err
	}

	if req.ApplyMode == "" {
		if err := s.prefRepo.Delete(ctx, userId, id, nil); err != nil {
			return CompanyResponse{}, err
		}
	} else {
		pref, err := s.prefRepo.Get(ctx, userId, id, nil)
		if err != nil {
			return CompanyResponse{}, err
		}
		if pref == nil {
			pref = &entity.UserCompanyPref{UserId: userId, CompanyId: id}
		}
		pref.ApplyMode = companyapplymodeenum.CompanyApplyMode(req.ApplyMode)
		if _, err := s.prefRepo.Save(ctx, *pref, nil); err != nil {
			return CompanyResponse{}, err
		}
	}

	logger.GetLogger().InfoCtx(ctx, "user %s set apply mode %q for company %s", userId, req.ApplyMode, company.Name)

	mine, err := s.myModes(ctx, userId, []entity.Company{company})
	if err != nil {
		return CompanyResponse{}, err
	}

	return withMine(toResponse(company), mine), nil
}

// myModes returns the user's own apply mode per company id, for the given companies.
func (s *companyService) myModes(
	ctx context.Context, userId string, companies []entity.Company,
) (map[string]companyapplymodeenum.CompanyApplyMode, httperror.AppError) {
	mine := map[string]companyapplymodeenum.CompanyApplyMode{}
	if userId == "" || s.prefRepo == nil {
		return mine, nil
	}

	ids := make([]string, 0, len(companies))
	for _, c := range companies {
		if !slices.Contains(ids, c.ID) {
			ids = append(ids, c.ID)
		}
	}

	prefs, err := s.prefRepo.GetForCompanies(ctx, userId, ids, nil)
	if err != nil {
		return nil, err
	}

	for _, p := range prefs {
		mine[p.CompanyId] = p.ApplyMode
	}

	return mine, nil
}

func withMine(r CompanyResponse, mine map[string]companyapplymodeenum.CompanyApplyMode) CompanyResponse {
	if m, ok := mine[r.Id]; ok {
		r.MyApplyMode = &m
	}

	return r
}

package apply

import (
	"context"
	"slices"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// trackBlocks counts login walls and CAPTCHAs in a row for a company, over all users. At APPLY_BLOCKSBEFOREMANUAL
// the company switches to MANUAL and the users with jobs waiting there are told; a form that went through
// starts the count again. Errors are logged: the attempt itself is already saved.
func (s *applyService) trackBlocks(ctx context.Context, company entity.Company, outcome applier.Outcome, userId string) {
	log := logger.GetLogger()
	repo := s.repo.CompanyRepository

	switch outcome {
	case applier.OutcomeFilled, applier.OutcomeSubmitted, applier.OutcomeNeedsInput:
		if company.ConsecutiveBlocks > 0 {
			if err := repo.ResetBlocks(ctx, company.ID, nil); err != nil {
				log.ErrorCtx(ctx, "resetting blocks for company %s failed: %s", company.ID, err.Message)
			}
		}
		return
	case applier.OutcomeCaptcha, applier.OutcomeLogin:
	default:
		return
	}

	count, err := repo.AddBlock(ctx, company.ID, nil)
	if err != nil {
		log.ErrorCtx(ctx, "counting a block for company %s failed: %s", company.ID, err.Message)
		return
	}
	if s.settings.BlocksBeforeManual < 1 || count < s.settings.BlocksBeforeManual || company.ApplyMode == companyapplymodeenum.MANUAL {
		return
	}

	reason := applymodereasonenum.BLOCKED_REPEATEDLY
	if err := repo.SetApplyMode(ctx, company.ID, companyapplymodeenum.MANUAL, &reason, nil); err != nil {
		log.ErrorCtx(ctx, "switching company %s to MANUAL failed: %s", company.ID, err.Message)
		return
	}
	log.InfoCtx(ctx, "company %s (%s) switched to MANUAL after %d login walls or CAPTCHAs in a row", company.Name, company.ID, count)

	if s.notifier == nil {
		return
	}

	users, err := s.repo.UserJobMatchRepository.UserIdsWaitingAt(ctx, company.ID, nil)
	if err != nil {
		log.ErrorCtx(ctx, "finding users to tell about company %s failed: %s", company.ID, err.Message)
		return
	}
	if !slices.Contains(users, userId) {
		users = append(users, userId)
	}

	company.ApplyMode, company.ApplyModeReason, company.ConsecutiveBlocks = companyapplymodeenum.MANUAL, &reason, count
	if err := s.notifier.CompanySwitchedToManual(ctx, users, company); err != nil {
		log.ErrorCtx(ctx, "telling users about company %s failed: %s", company.ID, err.Message)
	}
}

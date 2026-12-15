package resume

import (
	"context"
	"math"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	maxExperienceYears = 50
	tenths             = 10
	minGraduationYear  = 1970
	maxGraduationYear  = 2040
)

// readFocus asks the AI what the resume is aimed at (role, main stack) and for every skill it shows, and stores
// them on the version: the AI's skills replace the dictionary's suggestions. A role and stack the user corrected
// are kept; only the skills are refreshed. Contact details and the user's name are removed first. A failure
// leaves FocusAt empty and the dictionary's suggestions in place; DescribeMissing tries again.
func (s *resumeService) readFocus(ctx context.Context, version *entity.ResumeVersion) {
	if s.embedder == nil || !s.embedder.HasLLM() || version.ExtractedText == nil || version.FocusAt != nil {
		return
	}

	focus, err := s.embedder.DescribeResume(ctx, s.redacted(ctx, version.UserId, *version.ExtractedText))
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "reading resume version %s failed, will try again later: %v", version.ID, err)
		return
	}

	now := s.now()
	if !version.FocusEdited {
		version.FocusRole, version.FocusStack = &focus.Role, focus.MainStack
	}
	version.FocusSummary, version.FocusDomains = &focus.Summary, focus.Domains
	years := math.Round(min(max(focus.ExperienceYears, 0), maxExperienceYears)*tenths) / tenths
	version.FocusExperienceYears = &years
	version.FocusGraduationYear = nil
	if focus.GraduationYear >= minGraduationYear && focus.GraduationYear <= maxGraduationYear {
		version.FocusGraduationYear = &focus.GraduationYear
	}
	if len(focus.Skills) > 0 {
		version.SuggestedSkills = focus.Skills
	}
	version.FocusAt = &now

	logger.GetLogger().InfoCtx(ctx, "resume version %s reads as %q (%s), %d skills, by %s",
		version.ID, focus.Role, strings.Join(focus.MainStack, ", "), len(focus.Skills), focus.Provider)
}

// DescribeMissing reads resumes the AI hasn't read yet (new deploys, earlier failures), a batch at a time, and
// re-runs matching for their owners.
func (s *resumeService) DescribeMissing(ctx context.Context) (int, httperror.AppError) {
	if s.embedder == nil || !s.embedder.HasLLM() {
		return 0, nil
	}

	versions, err := s.versionRepo.GetUndescribed(ctx, s.settings.DescribeBatch, s.settings.Ats.MaxTries, nil)
	if err != nil {
		return 0, err
	}

	described := 0
	changed := map[string]bool{}
	for i := range versions {
		v := &versions[i]
		hadFocus, hadSections := v.FocusAt != nil, v.Structured.Val != nil
		if !hadFocus {
			s.readFocus(ctx, v)
		}
		if !hadSections && v.AtsAttempts < s.settings.Ats.MaxTries {
			s.checkStored(ctx, v)
		}
		// saved even when the AI failed (a report without the content part is still useful), which also moves the
		// version to the back of the queue so one that keeps failing can't hold up the others
		if _, err := s.versionRepo.Save(ctx, *v, nil); err != nil {
			return described, err
		}
		if !hadFocus && v.FocusAt != nil {
			changed[v.UserId] = true // matching uses the focus; the sections are for the ATS check only
		}
		if (!hadFocus && v.FocusAt != nil) || (!hadSections && v.Structured.Val != nil) {
			described++
		}
	}

	for userId := range changed {
		s.notifyChanged(ctx, userId)
	}

	if described > 0 {
		logger.GetLogger().InfoCtx(ctx, "read %d resumes for matching", described)
	}

	return described, nil
}

// UpdateFocus stores the user's correction of what the resume is aimed at; the AI won't overwrite it.
func (s *resumeService) UpdateFocus(
	ctx context.Context, userId string, resumeId string, req UpdateFocusRequest,
) (ResumeResponse, httperror.AppError) {
	resume, err := s.getResume(ctx, userId, resumeId)
	if err != nil {
		return ResumeResponse{}, err
	}

	if resume.State != resumestateenum.CONFIRMED || resume.CurrentVersionId == nil {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgConfirmFirst)
	}

	version, err := s.versionRepo.GetById(ctx, *resume.CurrentVersionId, nil)
	if err != nil {
		return ResumeResponse{}, err
	}
	if version == nil {
		return ResumeResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgResumeNotFound)
	}

	dict := skills.Default()
	stack := []string{}
	seen := map[string]bool{}
	for _, sk := range req.MainStack {
		name := dict.Normalize(sk)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		stack = append(stack, name)
	}

	role := strings.TrimSpace(req.Role)
	now := s.now()
	version.FocusRole, version.FocusStack, version.FocusEdited = &role, stack, true
	if version.FocusAt == nil {
		version.FocusAt = &now
	}

	if _, err := s.versionRepo.Save(ctx, *version, nil); err != nil {
		return ResumeResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s corrected the focus of resume %s to %q", userId, resumeId, role)
	s.notifyChanged(ctx, userId)

	return s.reload(ctx, userId, resume.ID)
}

// redacted is resume text as it may leave for an AI provider (reading or embedding): without email addresses,
// links, phone numbers or the user's name.
func (s *resumeService) redacted(ctx context.Context, userId string, text string) string {
	names := []string{}
	if user, err := s.userRepo.GetById(ctx, userId, nil); err == nil && user != nil && user.Name != nil {
		names = append(names, *user.Name)
	}

	return llm.RedactContacts(text, names...)
}

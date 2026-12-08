package apply

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const noteSubmitLocked = "not submitted: APPLY_SUBMITENABLED is off on this server"

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

// attemptRun carries one attempt through the flow.
type attemptRun struct {
	req     AttemptRequest
	match   entity.UserJobMatch
	job     entity.Job
	company entity.Company
	handler applier.Applier
	attempt entity.ApplyAttempt
}

// RunAttempt fills one application form. A real submission needs three locks open (the
// user's dry_run off, APPLY_SUBMITENABLED on, a handler that supports submit); otherwise
// the form is filled and screenshotted but never sent.
func (s *applyService) RunAttempt(ctx context.Context, req AttemptRequest) httperror.AppError {
	if !req.Manual {
		defer func() {
			s.clearNextApply(ctx, req.UserId)
			if err := s.ScheduleNext(ctx, req.UserId); err != nil {
				logger.GetLogger().ErrorCtx(ctx, "scheduling next application for user %s failed: %s", req.UserId, err.Message)
			}
		}()
	}

	run, ok, err := s.prepare(ctx, req)
	if err != nil || !ok {
		return err
	}

	controls, err := s.controls.GetOrCreate(ctx, req.UserId)
	if err != nil {
		return err
	}

	submit := s.settings.SubmitEnabled && run.handler.SupportsSubmit() && ((!controls.DryRun && !req.Manual) || req.SubmitNow)
	if req.SubmitNow && !submit {
		logger.GetLogger().InfoCtx(ctx, "submit for real of match %s skipped: submission is off or not supported", run.match.ID)
		return nil
	}

	started, err := s.start(ctx, run, !submit)
	if err != nil || !started {
		return err
	}

	if !controls.DryRun && !req.Manual && !s.settings.SubmitEnabled {
		run.attempt.Notes = append(run.attempt.Notes, noteSubmitLocked)
	}

	result, runErr := s.fill(ctx, run, submit)

	if err := s.finish(ctx, run, result, runErr); err != nil {
		return err
	}

	if submit && runErr == nil {
		s.pauseAfterLiveFailures(ctx, req.UserId)
	}

	return nil
}

// prepare loads the match and checks it may be applied for now.
func (s *applyService) prepare(ctx context.Context, req AttemptRequest) (*attemptRun, bool, httperror.AppError) {
	log := logger.GetLogger()

	match, err := s.repo.UserJobMatchRepository.GetById(ctx, req.UserId, req.MatchId, nil)
	if err != nil || match == nil {
		return nil, false, err
	}

	if !canStart(match.Status, req.Manual) {
		log.InfoCtx(ctx, "skipping match %s: status is %s", match.ID, match.Status)
		return nil, false, nil
	}

	if req.Manual {
		if problem, err := s.controls.CheckSetup(ctx, req.UserId); err != nil || problem != "" {
			log.InfoCtx(ctx, "skipping dry run of match %s: %s", match.ID, problem)
			return nil, false, err
		}
	} else if canRun, err := s.controls.CanRun(ctx, req.UserId); err != nil || !canRun.Allowed {
		log.InfoCtx(ctx, "not applying for user %s now: %s", req.UserId, canRun.Reason)
		return nil, false, err
	}

	job, company, err := s.jobAndCompany(ctx, match.JobId, match.CompanyId)
	if err != nil {
		return nil, false, err
	}

	if job == nil || company == nil || job.Status != jobstatusenum.OPEN {
		reason := reasonClosed
		_, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, match.ID, startableFrom(req.Manual), matchstatusenum.EXPIRED, &reason, nil)
		return nil, false, err
	}

	handler := s.registry.For(*job, *company)
	if handler == nil {
		if req.Manual {
			log.InfoCtx(ctx, "dry run of match %s skipped: %s forms are not automated", match.ID, job.ATS)
			return nil, false, nil
		}
		return nil, false, s.parkForHand(ctx, *match, *job, *company, manualreasonenum.NO_HANDLER, fmt.Sprintf(detailUnsupported, job.ATS))
	}

	// the company may have switched to applying by hand since this application was scheduled
	if !req.Manual {
		if byHand, err := s.appliesByHand(ctx, match.UserId, *company); err != nil {
			return nil, false, err
		} else if byHand {
			return nil, false, s.parkForHand(ctx, *match, *job, *company, manualreasonenum.MANUAL_COMPANY,
				fmt.Sprintf(detailManualCompany, company.Name))
		}
	}

	return &attemptRun{req: req, match: *match, job: *job, company: *company, handler: handler}, true, nil
}

// start records the attempt as STARTED under an advisory lock, so the same job is never
// filled twice at once and never submitted twice.
func (s *applyService) start(ctx context.Context, run *attemptRun, dryRun bool) (bool, httperror.AppError) {
	started := false

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		locked, err := s.repo.ApplyAttemptRepository.LockUserJob(ctx, run.match.UserId, run.job.ID, tx)
		if err != nil || !locked {
			return err
		}

		busy, err := s.repo.ApplyAttemptRepository.HasRunningOrSubmitted(ctx, run.match.UserId, run.job.ID, tx)
		if err != nil || busy {
			return err
		}

		moved, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, run.match.ID, startableFrom(run.req.Manual),
			matchstatusenum.APPLYING, nil, tx)
		if err != nil || !moved {
			return err
		}

		run.attempt, err = s.repo.ApplyAttemptRepository.Save(ctx, entity.ApplyAttempt{
			UserId:          run.match.UserId,
			MatchId:         run.match.ID,
			JobId:           run.job.ID,
			CompanyId:       run.company.ID,
			ResumeVersionId: run.match.ResumeVersionId,
			ATS:             run.handler.ATS(),
			Status:          attemptstatusenum.STARTED,
			IsDryRun:        dryRun,
			Manual:          run.req.Manual,
			FormURL:         run.handler.FormURL(run.job, run.company),
			Answers:         entity.FilledAnswers{},
			StartedAt:       s.now(),
		}, tx)
		started = err == nil

		return err
	})
	if err != nil {
		return false, err
	}

	if !started {
		logger.GetLogger().InfoCtx(ctx, "match %s is already running or applied; skipping", run.match.ID)
	}

	return started, nil
}

// fill opens a browser page and lets the ATS handler fill the form.
func (s *applyService) fill(ctx context.Context, run *attemptRun, submit bool) (applier.ApplyResult, error) {
	log := logger.GetLogger()

	resumePath, cleanup, err := s.resumeFile(ctx, run.match.ResumeVersionId)
	if err != nil {
		return applier.ApplyResult{}, err
	}
	defer cleanup()

	resolver, appErr := s.newMapper(ctx, run)
	if appErr != nil {
		return applier.ApplyResult{}, fmt.Errorf("loading your answers: %s", appErr.Message)
	}

	page, release, err := s.pool.Acquire(ctx)
	if err != nil {
		return applier.ApplyResult{}, err
	}
	defer release()

	log.InfoCtx(ctx, "filling %s form for match %s (%s, dry run %t)", run.handler.ATS(), run.match.ID, run.job.Title, !submit)

	return run.handler.Apply(ctx, page, applier.ApplyInput{
		FormURL: run.attempt.FormURL, ResumePath: resumePath, Resolver: resolver, Submit: submit,
	})
}

// resumeFile downloads the chosen resume version to a temp folder, under its original name.
func (s *applyService) resumeFile(ctx context.Context, versionId string) (string, func(), error) {
	version, appErr := s.repo.ResumeVersionRepository.GetById(ctx, versionId, nil)
	if appErr != nil {
		return "", nil, fmt.Errorf("loading resume: %s", appErr.Message)
	}
	if version == nil {
		return "", nil, fmt.Errorf("resume version %s not found", versionId)
	}

	file, appErr := s.files.Get(ctx, version.StorageKey)
	if appErr != nil {
		return "", nil, fmt.Errorf("downloading resume: %s", appErr.Message)
	}
	defer func() { _ = file.Body.Close() }()

	dir, err := os.MkdirTemp("", "autoapply-resume-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	name := strings.TrimSpace(unsafeFileChars.ReplaceAllString(filepath.Base(version.FileName), ""))
	if name == "" || name == "." {
		name = "resume.pdf"
	}

	path := filepath.Join(dir, name)

	out, err := os.Create(path) //nolint:gosec // path is inside our own temp dir
	if err != nil {
		cleanup()
		return "", nil, err
	}

	if _, err := io.Copy(out, file.Body); err != nil {
		_ = out.Close()
		cleanup()
		return "", nil, err
	}

	if err := out.Close(); err != nil {
		cleanup()
		return "", nil, err
	}

	return path, cleanup, nil
}

func (s *applyService) newMapper(ctx context.Context, run *attemptRun) (*mapper, httperror.AppError) {
	return s.buildMapper(ctx, run.match.UserId, run.match.ResumeId, run.job.JdHash, run.company.Name)
}

// buildMapper loads what the field mapper answers from: the user's profile, answer bank and skill years, plus the
// resume's role tags and the job's role category (which pick answer variants).
func (s *applyService) buildMapper(
	ctx context.Context, userId string, resumeId string, jdHash string, company string,
) (*mapper, httperror.AppError) {
	profile, err := s.repo.ProfileRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		profile = &entity.Profile{}
	}

	answers, err := s.repo.AnswerRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.SkillYearRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	skillYears := make(map[string]float64, len(rows))
	for _, r := range rows {
		skillYears[strings.ToLower(r.Skill)] = r.Years
	}

	var variants []string
	if resume, err := s.repo.ResumeRepository.GetById(ctx, userId, resumeId, nil); err != nil {
		return nil, err
	} else if resume != nil {
		variants = append(variants, resume.RoleTags...)
	}
	if analysis, err := s.repo.JDAnalysisRepository.GetByHash(ctx, jdHash, nil); err != nil {
		return nil, err
	} else if analysis != nil {
		variants = append(variants, analysis.RoleCategory)
	}

	return &mapper{
		profile: *profile, answers: answers, skillYears: skillYears, variants: variants, company: company,
		fieldAI: s.fieldAI, threshold: s.settings.AnswerMatchThreshold,
	}, nil
}

// finish stores how the attempt ended and moves the match on.
func (s *applyService) finish(ctx context.Context, run *attemptRun, result applier.ApplyResult, runErr error) httperror.AppError {
	log := logger.GetLogger()
	now := s.now()

	attempt := run.attempt
	attempt.FinishedAt = &now
	attempt.Answers = toAnswers(result.Filled)
	attempt.Notes = append(attempt.Notes, result.Notes...)
	if result.FinalURL != "" {
		attempt.FinalURL = &result.FinalURL
	}
	attempt.ScreenshotKey = s.saveScreenshot(ctx, &attempt, result.Screenshot)

	if runErr != nil {
		return s.fail(ctx, run, attempt, runErr)
	}

	var item *entity.ManualApplyItem

	status, reason, park, known := outcomeOf(&attempt, result)
	if !known {
		return s.fail(ctx, run, attempt, fmt.Errorf("form handler returned unknown outcome %q", result.Outcome))
	}

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		saved, err := s.repo.ApplyAttemptRepository.Save(ctx, attempt, tx)
		if err != nil {
			return err
		}
		attempt = saved

		if _, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, run.match.ID,
			[]matchstatusenum.MatchStatus{matchstatusenum.APPLYING}, status, reason, tx); err != nil {
			return err
		}

		if attempt.Status == attemptstatusenum.DONE {
			if err := s.settleRequeued(ctx, tx, run.match, manualstatusenum.BOT_DONE, nil); err != nil {
				return err
			}
			return s.record(ctx, tx, run, attempt)
		}

		if park == nil {
			return nil
		}

		park.match, park.job, park.companyName = run.match, run.job, run.company.Name
		park.attemptId, park.answers, park.screenshotKey = &attempt.ID, attempt.Answers, attempt.ScreenshotKey
		item, err = s.park(ctx, tx, *park)

		return err
	})
	if err != nil {
		return err
	}

	log.InfoCtx(ctx, "attempt %s for match %s ended %s (%d fields filled, %d missing)",
		attempt.ID, run.match.ID, attempt.Status, len(result.Filled), len(result.Missing))
	s.notify(ctx, attempt, item)
	s.trackBlocks(ctx, run.company, result.Outcome, run.match.UserId)

	return nil
}

// record writes the history entry for a finished attempt.
func (s *applyService) record(ctx context.Context, tx *gorm.DB, run *attemptRun, attempt entity.ApplyAttempt) httperror.AppError {
	if s.recorder == nil {
		return nil
	}

	origin := applicationoriginenum.AUTO
	if run.req.Manual && !run.req.SubmitNow {
		origin = applicationoriginenum.TEST
	}

	_, err := s.recorder.Record(ctx, tx, history.RecordInput{
		Match: run.match, Job: run.job, Company: run.company, AttemptId: &attempt.ID, Answers: attempt.Answers,
		ScreenshotKey: attempt.ScreenshotKey, IsDryRun: attempt.IsDryRun, Origin: origin,
	})

	return err
}

// fail records a page error. Before the last try the match goes back to the queue and River
// retries with backoff; on the last try it is marked FAILED.
func (s *applyService) fail(ctx context.Context, run *attemptRun, attempt entity.ApplyAttempt, runErr error) httperror.AppError {
	message := runErr.Error()
	attempt.Status = attemptstatusenum.FAILED
	attempt.Error = &message

	final := run.req.Final || run.req.Manual
	status := matchstatusenum.QUEUED
	if final {
		status = matchstatusenum.FAILED
	}

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if _, err := s.repo.ApplyAttemptRepository.Save(ctx, attempt, tx); err != nil {
			return err
		}
		if _, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, run.match.ID,
			[]matchstatusenum.MatchStatus{matchstatusenum.APPLYING}, status, &message, tx); err != nil {
			return err
		}
		if !final {
			return nil
		}
		// the retry after the user's answers failed for good: the job is theirs to apply to by hand again
		detail := fmt.Sprintf(detailRetryFailed, message)
		return s.settleRequeued(ctx, tx, run.match, manualstatusenum.PENDING, &detail)
	})
	if err != nil {
		return err
	}

	logger.GetLogger().WarnCtx(ctx, "attempt %s for match %s failed (final %t): %s", attempt.ID, run.match.ID, final, message)

	if final {
		s.notify(ctx, attempt, nil)
		return nil
	}

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "application form failed: "+message)
}

func (s *applyService) saveScreenshot(ctx context.Context, attempt *entity.ApplyAttempt, shot []byte) *string {
	if len(shot) == 0 {
		return nil
	}

	if !s.files.IsConfigured() {
		attempt.Notes = append(attempt.Notes, "screenshot not saved: file storage is not configured")
		return nil
	}

	key := fmt.Sprintf("%s/%s/%s/filled.jpg", screenshotFolder, attempt.UserId, attempt.ID)
	if err := s.files.Put(ctx, key, contentTypeJPEG, shot); err != nil {
		attempt.Notes = append(attempt.Notes, "screenshot not saved: "+err.Message)
		return nil
	}

	return &key
}

func toAnswers(filled []applier.FilledField) entity.FilledAnswers {
	answers := make(entity.FilledAnswers, 0, len(filled))
	for _, f := range filled {
		answers = append(answers, entity.FilledAnswer{Label: f.Label, Value: f.Value, Source: f.Source, Required: f.Required})
	}

	return answers
}

func strPtr(s string) *string {
	return &s
}

// refusalOf is what the form said when it refused the submit, from the engine's note.
func refusalOf(notes []string) string {
	for _, n := range notes {
		if strings.HasPrefix(n, applier.NoteRefused) {
			return strings.TrimPrefix(strings.TrimPrefix(n, applier.NoteRefused), ": ")
		}
	}

	return "no message"
}

// pauseAfterLiveFailures pauses live applying when the last LiveFailureStop real submissions were all refused or
// unclear, and tells the user why.
func (s *applyService) pauseAfterLiveFailures(ctx context.Context, userId string) {
	limit := s.settings.LiveFailureStop
	if limit <= 0 {
		return
	}

	recent, err := s.repo.ApplyAttemptRepository.LastLive(ctx, userId, limit, nil)
	if err != nil || len(recent) < limit {
		return
	}

	for _, a := range recent {
		if !liveFailure(a) {
			return
		}
	}

	reason := fmt.Sprintf(reasonLivePaused, limit)
	if err := s.controls.PauseWithReason(ctx, userId, reason); err != nil {
		logger.GetLogger().ErrorCtx(ctx, "pausing user %s after live failures failed: %s", userId, err.Message)
		return
	}

	logger.GetLogger().WarnCtx(ctx, "paused live applying for user %s: %s", userId, reason)

	if s.notifier != nil {
		if err := s.notifier.LiveApplyingPaused(ctx, userId, reason); err != nil {
			logger.GetLogger().ErrorCtx(ctx, "telling user %s about the pause failed: %s", userId, err.Message)
		}
	}
}

// liveFailure: a real submission the form refused, or one that ended without a confirmation.
func liveFailure(a entity.ApplyAttempt) bool {
	for _, n := range a.Notes {
		if strings.HasPrefix(n, applier.NoteRefused) || n == applier.NoteUnsure {
			return true
		}
	}

	return false
}

// outcomeOf turns how the form ended into the attempt's status (set on attempt), the match's new status and
// reason, and the Manual apply item to open, if any. known is false for an outcome the engine doesn't define.
func outcomeOf(attempt *entity.ApplyAttempt, result applier.ApplyResult) (
	status matchstatusenum.MatchStatus, reason *string, park *parkInput, known bool,
) {
	switch result.Outcome {
	case applier.OutcomeFilled:
		attempt.Status, attempt.IsDryRun, status = attemptstatusenum.DONE, true, matchstatusenum.DRY_RUN
		reason = strPtr(reasonDryRun)
	case applier.OutcomeSubmitted:
		attempt.Status, attempt.IsDryRun, status = attemptstatusenum.DONE, false, matchstatusenum.APPLIED
		reason = strPtr(reasonSubmitted)
	case applier.OutcomeUnsure:
		// treated as sent: a DONE live attempt is never filled again
		attempt.Status, attempt.IsDryRun, status = attemptstatusenum.DONE, false, matchstatusenum.APPLIED
		reason = strPtr(reasonUnsure)
	case applier.OutcomeRefused:
		detail := fmt.Sprintf(detailRefused, refusalOf(result.Notes))
		attempt.Status, status, reason = attemptstatusenum.BLOCKED, matchstatusenum.BLOCKED, strPtr(detail)
		park = &parkInput{reason: manualreasonenum.SUBMIT_REFUSED, detail: detail}
	case applier.OutcomeEmailCode:
		attempt.Status, status, reason = attemptstatusenum.BLOCKED, matchstatusenum.BLOCKED, strPtr(detailEmailCode)
		park = &parkInput{reason: manualreasonenum.EMAIL_CODE, detail: detailEmailCode}
	case applier.OutcomeClosed:
		attempt.Status, status, reason = attemptstatusenum.EXPIRED, matchstatusenum.EXPIRED, strPtr(reasonClosed)
	case applier.OutcomeCaptcha, applier.OutcomeLogin:
		queueReason, detail := manualreasonenum.CAPTCHA, detailCaptcha
		if result.Outcome == applier.OutcomeLogin {
			queueReason, detail = manualreasonenum.LOGIN_REQUIRED, detailLogin
		}
		attempt.Status, status, reason = attemptstatusenum.BLOCKED, matchstatusenum.BLOCKED, strPtr(detail)
		park = &parkInput{reason: queueReason, detail: detail}
	case applier.OutcomeNeedsInput:
		attempt.Status, status, reason = attemptstatusenum.NEEDS_INPUT, matchstatusenum.NEEDS_INPUT, strPtr(detailNeedsInput)
		park = &parkInput{reason: manualreasonenum.NEEDS_INPUT, detail: detailNeedsInput, missing: result.Missing}
	default:
		return "", nil, nil, false
	}

	return status, reason, park, true
}

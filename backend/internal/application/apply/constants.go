package apply

const (
	MsgMatchNotFound       = "match not found"
	MsgMatchBusy           = "this application is running right now"
	MsgAlreadyApplied      = "you already applied to this job"
	MsgItemNotFound        = "manual apply item not found"
	MsgItemNotOpen         = "this item is already closed"
	MsgQuestionNotFound    = "question not found"
	MsgNoScreenshot        = "no screenshot for this item"
	MsgInvalidManualStatus = "status must be PENDING, REQUEUED, APPLIED, SKIPPED, SNOOZED, EXPIRED, ARCHIVED or BOT_DONE " +
		"(comma-separated for several)"
	MsgInvalidManualReason = "reason must be MANUAL_COMPANY, NO_HANDLER, CAPTCHA, LOGIN_REQUIRED, NEEDS_INPUT or INTERRUPTED"
	MsgAnswerNotAnOption   = "answer must be one of the question's options"
	MsgAnswerTooLong       = "answer is too long"
	MsgTooManyAnswers      = "send at most %d answers at once"
	MsgDryRunQueued        = "dry run queued; the worker fills the form within a minute without submitting"

	reasonManualApplied = "applied by hand from the Manual apply list"
	reasonSkipped       = "skipped in the Manual apply list"
	reasonDryRun        = "dry run: form filled, not submitted"
	reasonClosed        = "job is no longer open"

	detailCaptcha       = "The form shows a CAPTCHA. Open it, solve it and submit yourself."
	detailLogin         = "The site asks you to log in or create an account before applying."
	detailRetryFailed   = "The bot tried again after your answers but the form failed (%s). Apply by hand."
	detailNeedsInput    = "Some required questions have no saved answer. Answer them in the inbox and the application is retried."
	detailUnsupported   = "This job's application form (%s) is not automated yet. Apply by hand."
	detailManualCompany = "%s is set to apply by hand, so the bot doesn't open its forms."
	detailInterrupted   = "The worker stopped while filling this form. Check the job page before retrying."

	defaultPageSize  = 50
	manualPathPrefix = "/api/v1/manual-apply/"
	sourceResume     = "resume" // the resume upload field; nothing to copy
	screenshotFolder = "screenshots"
	contentTypeJPEG  = "image/jpeg"
)

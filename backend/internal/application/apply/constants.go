package apply

const (
	MsgMatchNotFound      = "match not found"
	MsgMatchBusy          = "this application is running right now"
	MsgAlreadyApplied     = "you already applied to this job"
	MsgItemNotFound       = "queue item not found"
	MsgItemNotOpen        = "this queue item is already closed"
	MsgQuestionNotFound   = "question not found"
	MsgNoScreenshot       = "no screenshot for this item"
	MsgInvalidQueueStatus = "status must be one of OPEN, REQUEUED, DONE, DISMISSED, EXPIRED"
	MsgInvalidQueueReason = "reason must be one of CAPTCHA, LOGIN_REQUIRED, NEEDS_INPUT, UNSUPPORTED, INTERRUPTED"
	MsgAnswerNotAnOption  = "answer must be one of the question's options"
	MsgAnswerTooLong      = "answer is too long"
	MsgTooManyAnswers     = "send at most %d answers at once"
	MsgDryRunQueued       = "dry run queued; the worker fills the form within a minute without submitting"

	reasonManualApplied = "applied by hand from the Continue-later queue"
	reasonDismissed     = "dismissed from the Continue-later queue"
	reasonDryRun        = "dry run: form filled, not submitted"
	reasonClosed        = "job is no longer open"

	detailCaptcha     = "The form shows a CAPTCHA. Open it, solve it and submit yourself."
	detailLogin       = "The site asks you to log in or create an account before applying."
	detailNeedsInput  = "Some required questions have no saved answer. Answer them in the inbox and the application is retried."
	detailUnsupported = "This job's application form (%s) is not automated yet. Apply by hand."
	detailInterrupted = "The worker stopped while filling this form. Check the job page before retrying."

	defaultPageSize  = 50
	screenshotFolder = "screenshots"
	contentTypeJPEG  = "image/jpeg"
)

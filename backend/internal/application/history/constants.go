package history

const (
	MsgApplicationNotFound = "application not found"
	MsgNoScreenshot        = "no screenshot for this application"
	MsgDryRunNotSent       = "a dry-run application was never sent, so its status can't change"
	MsgUnknownScreenshot   = "screenshot must be before or after"
	MsgNoteTooLong         = "note is too long"

	ScreenshotBefore = "before"
	ScreenshotAfter  = "after"

	defaultPageSize = 50
	dateLayout      = "2006-01-02"
	percent         = 100
	tenths          = 10
	hoursPerDay     = 24
	lakh            = 100000
	deletedResume   = "(deleted resume)"

	autoStopOnOfferReason = "offer from %s marked in history"
)

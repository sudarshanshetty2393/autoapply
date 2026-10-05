package control

const (
	hourMinuteLayout = "15:04"
	dateLayout       = "2006-01-02"
	minutesPerHour   = 60

	ReasonStopped        = "stopped"
	ReasonPaused         = "paused"
	ReasonPausedUntil    = "paused until %s"
	ReasonNoResume       = "confirm at least one active resume and its skill tags first"
	ReasonNoProfile      = "fill in your name, email and phone in your profile first"
	ReasonOutsideHours   = "outside active hours %s–%s (%s)"
	ReasonDailyLimit     = "daily limit reached (%d of %d)"
	ReasonHourlyLimit    = "hourly limit reached (%d of %d)"
	ReasonAutoStopTotal  = "auto-stopped after %d applications"
	ReasonStoppedByUser  = "stopped by you"
	ReasonReady          = "ready"
	MsgPauseInPast       = "until must be in the future"
	MsgPauseFormat       = "until must be a date (YYYY-MM-DD) or a time (RFC 3339)"
	MsgCannotStartPrefix = "cannot start: "
	MsgStartOutsideHours = "it's %s, outside your active hours %s–%s (%s). Change them in Settings to start now"
)

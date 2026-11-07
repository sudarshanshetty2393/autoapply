package notification

const (
	channelTelegram = "TELEGRAM"

	MsgTelegramOff       = "Telegram is not set up on this server (TELEGRAM_BOTTOKEN, TELEGRAM_BOTUSERNAME)"
	MsgNotLinked         = "link Telegram first"
	MsgTestQueued        = "test message queued"
	MsgNotificationGone  = "notification not found"
	linkURLFormat        = "https://t.me/%s?start=%s"
	linkCodeBytes        = 16
	dateLayout           = "2006-01-02"
	maxErrorInMessage    = 200
	telegramClientErrors = 400

	textLinked      = "Linked ✅ You'll get VighnaX alerts here. Send /stop to turn them off."
	textLinkExpired = "This link has expired or was already used. Create a new one in VighnaX settings."
	textStartHelp   = "Open the Telegram link from VighnaX settings to connect this chat."
	textStopped     = "Alerts are off and this chat is unlinked. Link again from VighnaX settings any time."
	textHelp        = "VighnaX sends your application alerts here. Send /stop to turn them off."
	textTest        = "🔔 Test alert from VighnaX. Alerts are working."

	textDryRunDone    = "🧪 Dry run: filled the %s form at %s (not submitted)."
	textApplied       = "✅ Applied: %s at %s."
	textAppliedUnsure = "⚠️ Submitted %s at %s, but the site showed no confirmation. Check your email before applying again."
	textLivePaused    = "⏸ VighnaX paused live applying: %s. Check the last attempts in History, then press Start."
	textNeedsYou      = "⏸ %s at %s needs you.\n%s"
	textQuestions     = "\nQuestions:\n• %s"
	textFailed        = "❌ Couldn't fill %s at %s: %s"
	textSummary       = "📊 VighnaX today\nApplied: %d (%d dry runs)\n" +
		"Waiting for you: %d to apply by hand, %d open questions\nFailed: %d\nNew matches: %d\nApplying is %s"
	textManualTop  = "\n\n✋ Apply by hand next:\n%s"
	textManualLine = "• %s at %s%s\n  %s"
	textManualMode = "✋ %s now needs applying by hand: its forms hit a login wall or CAPTCHA %d times in a row. " +
		"Its jobs go to your Manual apply list. You can switch it back in Companies."
	commandStart = "/start"
	commandStop  = "/stop"
)

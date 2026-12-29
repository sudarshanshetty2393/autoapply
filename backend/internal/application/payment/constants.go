package payment

const (
	MsgOff         = "Plans aren't on sale yet."
	MsgNotFound    = "payment not found"
	MsgBusy        = "The payment page can't be opened right now. Nothing was charged; try again in a moment."
	MsgCheckLater  = "We can't check the payment right now. If you paid, your plan starts by itself."
	MsgTooMany     = "You've started many payments in the last hour. Try again later."
	MsgBadPhone    = "Enter a 10-digit Indian mobile number."
	MsgHasBigger   = "You have Pro+ until %s."
	MsgNeedsPlan   = "The credit pack is added to Pro or Pro+."
	MsgNewPrice    = "The price is ₹%d now. Check it and try again."
	MsgPaidAhead   = "Your plan is already paid until %s."
	MsgCantRefund  = "only a paid payment can be refunded"
	MsgRefundNo    = "Cashfree didn't take the refund. Nothing was changed; look at the order in its dashboard."
	MsgAddress     = "Cashfree takes refunds only from listed servers. Add this server's IP address in its dashboard (IP Whitelisting)."
	MsgRefundLater = "Cashfree can't be reached. Nothing was changed; try again in a moment."

	problemAmount = "the amount paid isn't the price"
	problemRefund = "the refund failed at Cashfree: "

	dateFormat = "2 January 2006"

	// stateful answers to "did it go through?"
	StatePaid    = "PAID"
	StatePending = "PENDING"
	StateNotPaid = "NOT_PAID"

	adminRows   = 200
	settleBatch = 100
)

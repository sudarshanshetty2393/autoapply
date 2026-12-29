package paymentstatusenum

type PaymentStatus string

const (
	CREATED        PaymentStatus = "CREATED" // the user was sent to pay
	PAID           PaymentStatus = "PAID"
	EXPIRED        PaymentStatus = "EXPIRED" // never paid
	REFUND_PENDING PaymentStatus = "REFUND_PENDING"
	REFUNDED       PaymentStatus = "REFUNDED"
)

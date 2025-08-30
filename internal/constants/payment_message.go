package constants

const (
	TicketPaidPending      = "Ticket payment is pending confirmation"
	TicketPaidSuccessfully = "Ticket paid successfully"
	PaymentFetched         = "Payment fetched successfully"
)

const (
	ErrPayTicket         = "Failed to pay ticket"
	ErrTicketAlreadyPaid = "Ticket is already paid"
	ErrPaymentRequest    = "Failed to process payment request"
	ErrConflicPayment    = "There is a pending or successful payment for this ticket"
	ErrGetPaymentByID    = "Failed to get payment by ID"
	ErrPaymentNotFound   = "Payment not found"
)

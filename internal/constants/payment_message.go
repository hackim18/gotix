package constants

const (
	TicketPaidPending      = "Ticket payment is pending confirmation"
	TicketPaidSuccessfully = "Ticket paid successfully"
)

const (
	ErrPayTicket         = "Failed to pay ticket"
	ErrTicketAlreadyPaid = "Ticket is already paid"
	ErrPaymentRequest    = "Failed to process payment request"
	ErrConflicPayment    = "There is a pending or successful payment for this ticket"
)

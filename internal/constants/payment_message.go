package constants

const (
	TicketPaidPending        = "Ticket payment is pending confirmation"
	PaymentsFetched          = "Payments fetched successfully"
	TicketPaidSuccessfully   = "Ticket paid successfully"
	PaymentFetched           = "Payment fetched successfully"
	PaymentCallbackProcessed = "Payment callback processed successfully"
	SuccessSummaryReport     = "Summary report fetched successfully"
)

const (
	ErrPayTicket           = "Failed to pay ticket"
	ErrTicketAlreadyPaid   = "Ticket is already paid"
	ErrPaymentRequest      = "Failed to process payment request"
	ErrConflicPayment      = "There is a pending or successful payment for this ticket"
	ErrGetPaymentByID      = "Failed to get payment by ID"
	ErrPaymentNotFound     = "Payment not found"
	ErrUpdatePaymentStatus = "Failed to update payment status"
	ErrUpdateTicketStatus  = "Failed to update ticket status"
	ErrGetSummaryReport    = "Failed to get summary report"

	ErrInvalidPaymentSignature   = "Invalid payment notification signature"
	ErrPaymentCallbackUnverified = "Payment callback cannot be verified"
)

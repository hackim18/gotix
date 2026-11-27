package constants

const (
	TicketsFetched = "Tickets fetched successfully"
	TicketFetched  = "Ticket fetched successfully"
	TicketCreated  = "Ticket created successfully"
	TicketCanceled = "Ticket canceled successfully"
)

const (
	ErrGetAllPayments               = "Failed to get all payments"
	ErrGetTickets                   = "Failed to get tickets"
	ErrGetTicketByID                = "Failed to get ticket by ID"
	ErrCreateTicket                 = "Failed to create ticket"
	ErrNoTicketsFound               = "No tickets found"
	ErrTicketNotFound               = "Ticket not found"
	ErrTicketAlreadyCancelled       = "Ticket is already cancelled"
	ErrCannotCancelPaidTicket       = "Cannot cancel a paid ticket"
	ErrCannotCancelPendingPayment   = "Cannot cancel a ticket with a pending payment"
	ErrTicketNotAvailableForPayment = "Ticket is already paid or not available for payment"
)

package constants

const (
	TicketsFetched = "Tickets fetched successfully"
	TicketFetched  = "Ticket fetched successfully"
	TicketCreated  = "Ticket created successfully"
	TicketCanceled = "Ticket canceled successfully"
)

const (
	ErrGetTickets             = "Failed to get tickets"
	ErrGetTicketByID          = "Failed to get ticket by ID"
	ErrCreateTicket           = "Failed to create ticket"
	ErrNoTicketsFound         = "No tickets found"
	ErrTicketNotFound         = "Ticket not found"
	ErrTicketAlreadyCancelled = "Ticket is already cancelled"
	ErrCannotCancelPaidTicket = "Cannot cancel a paid ticket"
)

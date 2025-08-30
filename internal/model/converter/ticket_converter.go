package converter

import (
	"gotix/internal/entity"
	"gotix/internal/model"
)

func TicketsToTicketResponses(tickets []entity.Ticket) []model.TicketResponse {
	responses := make([]model.TicketResponse, len(tickets))
	for i, ticket := range tickets {
		responses[i] = model.TicketResponse{
			ID:         ticket.ID,
			UserID:     ticket.UserID,
			ScheduleID: ticket.ScheduleID,
			SeatID:     ticket.SeatID,
			Status:     string(ticket.Status),
			Schedule:   *ScheduleToScheduleResponse(&ticket.Schedule),
			Seat:       *SeatToSeatResponse(&ticket.Seat),
			User:       *UserToResponse(&ticket.User),
			CreatedAt: ticket.CreatedAt,
			UpdatedAt: ticket.UpdatedAt,
		}
	}
	return responses
}

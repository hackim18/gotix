package converter

import (
	"gotix/internal/entity"
	"gotix/internal/model"
)

func SeatsToSeatResponses(seats []entity.Seat) []model.SeatResponse {
	responses := make([]model.SeatResponse, len(seats))
	for i, seat := range seats {
		responses[i] = model.SeatResponse{
			ID:         seat.ID,
			ScheduleID: seat.ScheduleID,
			SeatNumber: seat.SeatNumber,
			IsBooked:   seat.IsBooked,
			Schedule:   *ScheduleToScheduleResponse(&seat.Schedule),
			CreatedAt:  seat.CreatedAt,
			UpdatedAt:  seat.UpdatedAt,
		}
	}
	return responses
}

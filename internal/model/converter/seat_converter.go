package converter

import (
	"gotix/internal/entity"
	"gotix/internal/model"

	"github.com/google/uuid"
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

func SeatToSeatResponse(seat *entity.Seat) *model.SeatResponse {
	if seat == nil {
		return nil
	}
	return &model.SeatResponse{
		ID:         seat.ID,
		ScheduleID: seat.ScheduleID,
		SeatNumber: seat.SeatNumber,
		IsBooked:   seat.IsBooked,
		Schedule:   *ScheduleToScheduleResponse(&seat.Schedule),
		CreatedAt:  seat.CreatedAt,
		UpdatedAt:  seat.UpdatedAt,
	}
}

func ModelSeatsToEntitySeats(seats []model.Seat) []*entity.Seat {
	entities := make([]*entity.Seat, len(seats))
	for i, seat := range seats {
		uuidScheduleID, _ := uuid.Parse(seat.ScheduleID)
		entities[i] = &entity.Seat{
			ID:         seat.ID,
			ScheduleID: uuidScheduleID,
			SeatNumber: seat.SeatNumber,
			IsBooked:   seat.IsBooked,
			CreatedAt:  seat.CreatedAt,
			UpdatedAt:  seat.UpdatedAt,
			Schedule:   entity.Schedule{},
		}
	}
	return entities
}

package converter

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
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
		entities[i] = &entity.Seat{
			ID:         seat.ID,
			ScheduleID: seat.ScheduleID,
			SeatNumber: seat.SeatNumber,
			IsBooked:   seat.IsBooked,
			CreatedAt:  seat.CreatedAt,
			UpdatedAt:  seat.UpdatedAt,
			Schedule:   entity.Schedule{},
		}
	}
	return entities
}

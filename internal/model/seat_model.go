package model

import (
	"time"

	"github.com/google/uuid"
)

type SeatResponse struct {
	ID         uuid.UUID        `json:"id"`
	ScheduleID uuid.UUID        `json:"schedule_id"`
	SeatNumber string           `json:"seat_number"`
	IsBooked   bool             `json:"is_booked"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	Schedule   ScheduleResponse `json:"schedule"`
}

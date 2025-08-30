package model

import (
	"time"

	"github.com/google/uuid"
)

type GetAllTicketsRequest struct {
	Page   int     `form:"page" binding:"omitempty,min=1"`
	Size   int     `form:"size" binding:"omitempty,min=1,max=100"`
	Status *string `form:"status" binding:"omitempty,oneof=booked cancelled used"`
}

type TicketResponse struct {
	ID         uuid.UUID        `json:"id"`
	UserID     uuid.UUID        `json:"userId"`
	ScheduleID uuid.UUID        `json:"scheduleId"`
	SeatID     uuid.UUID        `json:"seatId"`
	Status     string           `json:"status"`
	CreatedAt  time.Time        `json:"createdAt"`
	UpdatedAt  time.Time        `json:"updatedAt"`
	Schedule   ScheduleResponse `json:"-"`
	Seat       SeatResponse     `json:"seat"`
	User       UserResponse     `json:"-"`
}

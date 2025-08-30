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

type GenerateSeatsRequest struct {
	Rows    int `json:"rows" validate:"required,min=1,max=26"`
	Columns int `json:"columns" validate:"required,min=1,max=100"`
}

type Seat struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ScheduleID uuid.UUID `gorm:"type:uuid;not null" json:"schedule_id"`
	SeatNumber string    `gorm:"type:varchar(10);not null" json:"seat_number"`
	IsBooked   bool      `gorm:"type:boolean;default:false" json:"is_booked"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

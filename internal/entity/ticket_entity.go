package entity

import (
	"time"

	"github.com/google/uuid"
)

type TicketStatus string

const (
	TicketBooked    TicketStatus = "booked"
	TicketCancelled TicketStatus = "cancelled"
)

type Ticket struct {
	ID         uuid.UUID    `gorm:"type:char(36);primaryKey" json:"id"`
	ScheduleID uuid.UUID    `gorm:"type:char(36);not null" json:"scheduleId"`
	UserID     uuid.UUID    `gorm:"type:char(36);not null" json:"userId"`
	SeatID     uuid.UUID    `gorm:"type:char(36);uniqueIndex;not null" json:"seatId"`
	Status     TicketStatus `gorm:"type:ENUM('booked','cancelled');default:'booked';not null" json:"status"`
	CreatedAt  time.Time    `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time    `gorm:"autoUpdateTime" json:"updatedAt"`

	Schedule Schedule `gorm:"foreignKey:ScheduleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"schedule"`
	User     User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user"`
	Seat     Seat     `gorm:"foreignKey:SeatID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"seat"`
}

func (Ticket) TableName() string {
	return "tickets"
}

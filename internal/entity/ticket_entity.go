package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TicketStatus string

const (
	TicketReserved  TicketStatus = "reserved"  // user pesan, belum bayar
	TicketPaid      TicketStatus = "paid"      // pembayaran sukses
	TicketCancelled TicketStatus = "cancelled" // user batalin manual
	TicketExpired   TicketStatus = "expired"   // tidak bayar sampai batas waktu
)

type Ticket struct {
	ID         uuid.UUID    `gorm:"type:char(36);primaryKey" json:"id"`
	ScheduleID uuid.UUID    `gorm:"type:char(36);not null" json:"scheduleId"`
	UserID     uuid.UUID    `gorm:"type:char(36);not null" json:"userId"`
	SeatID     uuid.UUID    `gorm:"type:char(36);index:idx_tickets_seat;not null" json:"seatId"`
	Status     TicketStatus `gorm:"type:ENUM('reserved','paid','cancelled','expired');not null" json:"status"`
	CreatedAt  time.Time    `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time    `gorm:"autoUpdateTime" json:"updatedAt"`

	Schedule Schedule `gorm:"foreignKey:ScheduleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"schedule"`
	User     User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user"`
	Seat     Seat     `gorm:"foreignKey:SeatID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"seat"`
}

func (Ticket) TableName() string {
	return "tickets"
}

func (m *Ticket) BeforeCreate(_ *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}

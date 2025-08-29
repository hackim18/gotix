package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Seat struct {
	ID         uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	ScheduleID uuid.UUID `gorm:"type:char(36);not null" json:"scheduleId"`
	SeatNumber string    `gorm:"type:varchar(10);not null" json:"seatNumber"`
	IsBooked   bool      `gorm:"type:boolean;default:false" json:"isBooked"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	Schedule Schedule `gorm:"foreignKey:ScheduleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"schedule"`
}

func (Seat) TableName() string {
	return "seats"
}

func (m *Seat) BeforeCreate(_ *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}

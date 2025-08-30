package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScheduleStatus string

const (
	StatusActive   ScheduleStatus = "Active"
	StatusOngoing  ScheduleStatus = "Ongoing"
	StatusFinished ScheduleStatus = "Finished"
)

type Schedule struct {
	ID         uuid.UUID      `gorm:"type:char(36);primaryKey" json:"id"`
	MovieID    uuid.UUID      `gorm:"type:char(36);not null" json:"movieId"`
	StudioName string         `gorm:"type:varchar(50);not null" json:"studioName"`
	ShowTime   time.Time      `gorm:"type:datetime;not null" json:"showTime"`
	Capacity   int            `gorm:"type:int;not null" json:"capacity"`
	Price      float64        `gorm:"type:decimal(10,2);not null" json:"price"`
	Status     ScheduleStatus `gorm:"type:ENUM('Active','Ongoing','Finished');default:'Active';not null" json:"status"`
	CreatedAt  time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`

	Movie Movie `gorm:"foreignKey:MovieID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"movie"`
}

func (Schedule) TableName() string {
	return "schedules"
}

func (m *Schedule) BeforeCreate(_ *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}

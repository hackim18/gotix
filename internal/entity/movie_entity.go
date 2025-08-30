package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MovieRating string

const (
	RatingG    MovieRating = "G"
	RatingPG   MovieRating = "PG"
	RatingPG13 MovieRating = "PG-13"
	RatingR    MovieRating = "R"
	RatingNC17 MovieRating = "NC-17"
)

type Movie struct {
	ID              uuid.UUID   `gorm:"type:char(36);primaryKey" json:"id"`
	Title           string      `gorm:"type:varchar(150);uniqueIndex;not null" json:"title"`
	Description     string      `gorm:"type:text;not null" json:"description"`
	DurationMinutes int         `gorm:"type:int;not null" json:"durationMinutes"`
	Rating          MovieRating `gorm:"type:ENUM('G','PG','PG-13','R','NC-17');not null;default:'PG'" json:"rating"`
	CreatedAt       time.Time   `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt       time.Time   `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (Movie) TableName() string {
	return "movies"
}

func (m *Movie) BeforeCreate(_ *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}

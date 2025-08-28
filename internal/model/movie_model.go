package model

import (
	"gotix/internal/entity"
	"time"

	"github.com/google/uuid"
)

type GetAllMoviesRequest struct {
	Page string `json:"page" validate:"omitempty,numeric,min=1"`
	Size string `json:"size" validate:"omitempty,numeric,min=1,max=100"`
}

type MovieResponse struct {
	ID              uuid.UUID          `json:"id"`
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	DurationMinutes int                `json:"duration_minutes"`
	Rating          entity.MovieRating `json:"rating"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

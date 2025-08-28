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

type CreateMovieRequest struct {
	Title           string             `json:"title" validate:"required,min=1,max=150"`
	Description     string             `json:"description" validate:"required,min=1"`
	DurationMinutes int                `json:"duration_minutes" validate:"required,min=1"`
	Rating          entity.MovieRating `json:"rating" validate:"required,oneof='G' 'PG' 'PG-13' 'R' 'NC-17'"`
}

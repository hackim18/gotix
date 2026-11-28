package model

import (
	"github.com/hackim18/gotix/internal/entity"

	"github.com/google/uuid"
)

type AccessTokenPayload struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
}
type Auth struct {
	UserID uuid.UUID       `json:"user_id"`
	Email  string          `json:"email" validate:"required,email"`
	Role   entity.UserRole `json:"role"`
}

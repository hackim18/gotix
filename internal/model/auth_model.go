package model

import (
	"github.com/google/uuid"
)

type AccessTokenPayload struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
}
type Auth struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username" validate:"required,min=3,max=50"`
	Email    string    `json:"email" validate:"required,email"`
}

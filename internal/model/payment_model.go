package model

import (
	"gotix/internal/entity"
	"time"

	"github.com/google/uuid"
)

type PaymentResponse struct {
	ID            uuid.UUID            `json:"id"`
	TicketID      uuid.UUID            `json:"ticket_id"`
	Amount        float64              `json:"amount"`
	PaymentMethod string               `json:"payment_method"`
	PaymentURL    string               `json:"payment_url,omitempty"`
	Status        entity.PaymentStatus `json:"status"`
	TransactionID *string              `json:"transaction_id,omitempty"`
	PaidAt        *time.Time           `json:"paid_at,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`

	Ticket TicketResponse `json:"-"`
}

type TransactionResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type CreateTransactionResponse struct {
	Amout       float64 `json:"amount"`
	Token       string  `json:"token"`
	RedirectURL string  `json:"redirect_url"`
	Status      string  `json:"status"`
}

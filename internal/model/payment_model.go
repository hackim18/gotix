package model

import (
	"github.com/hackim18/gotix/internal/entity"
	"time"

	"github.com/google/uuid"
)

type PaymentResponse struct {
	ID            uuid.UUID            `json:"id"`
	TicketID      uuid.UUID            `json:"ticket_id"`
	Amount        float64              `json:"amount"`
	PaymentMethod *string              `json:"payment_method"`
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

type PaymentCallbackRequest struct {
	OrderID           string `json:"order_id" validate:"required"`
	TransactionID     string `json:"transaction_id" validate:"required"`
	StatusCode        string `json:"status_code" validate:"required"`
	GrossAmount       string `json:"gross_amount" validate:"required"`
	PaymentType       string `json:"payment_type" validate:"required"`
	TransactionTime   string `json:"transaction_time" validate:"required"`
	TransactionStatus string `json:"transaction_status" validate:"required"`
	FraudStatus       string `json:"fraud_status,omitempty"`
	SignatureKey      string `json:"signature_key" validate:"required"`
}

type SummaryReportResponse struct {
	TotalTicketsSold int     `json:"total_tickets_sold"`
	TotalRevenue     float64 `json:"total_revenue"`
}

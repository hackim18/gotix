package converter

import (
	"gotix/internal/entity"
	"gotix/internal/model"
)

func PaymentToPaymentResponse(p *entity.Payment) *model.PaymentResponse {
	if p == nil {
		return nil
	}

	return &model.PaymentResponse{
		ID:            p.ID,
		TicketID:      p.TicketID,
		Amount:        p.Amount,
		PaymentMethod: p.PaymentMethod,
		PaymentURL:    p.PaymentURL,
		Status:        p.Status,
		TransactionID: p.TransactionID,
		PaidAt:        p.PaidAt,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
		Ticket:        *TicketToTicketResponse(&p.Ticket),
	}
}

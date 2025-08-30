package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "pending"
	PaymentSuccess PaymentStatus = "success"
	PaymentFailed  PaymentStatus = "failed"
	PaymentExpired PaymentStatus = "expired"
)

type Payment struct {
	ID            uuid.UUID     `gorm:"type:char(36);primaryKey" json:"id"`
	TicketID      uuid.UUID     `gorm:"type:char(36);not null" json:"ticketId"`
	Amount        float64       `gorm:"type:decimal(10,2);not null" json:"amount"`
	PaymentMethod *string       `gorm:"type:varchar(50);default:null" json:"paymentMethod,omitempty"`
	PaymentURL    string        `gorm:"type:text" json:"paymentUrl,omitempty"`
	Status        PaymentStatus `gorm:"type:ENUM('pending','success','failed','expired');default:'pending';not null" json:"status"`
	TransactionID *string       `gorm:"type:varchar(100);uniqueIndex" json:"transactionId,omitempty"`
	PaidAt        *time.Time    `gorm:"type:datetime" json:"paidAt,omitempty"`
	CreatedAt     time.Time     `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time     `gorm:"autoUpdateTime" json:"updatedAt"`

	Ticket Ticket `gorm:"foreignKey:TicketID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"ticket"`
}

func (Payment) TableName() string {
	return "payments"
}

func (m *Payment) BeforeCreate(_ *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}

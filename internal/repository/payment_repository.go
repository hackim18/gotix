package repository

import (
	"gotix/internal/entity"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	Repository[entity.Payment]
	Log *logrus.Logger
}

func NewPaymentRepository(log *logrus.Logger) *PaymentRepository {
	return &PaymentRepository{
		Log: log,
	}
}

func (r *PaymentRepository) CreatePayment(tx *gorm.DB, ticketID uuid.UUID, amount float64, paymentUrl string) error {
	payment := entity.Payment{
		TicketID:   ticketID,
		Amount:     amount,
		PaymentURL: paymentUrl,
	}

	if err := tx.Create(&payment).Error; err != nil {
		r.Log.Warnf("Failed to create payment: %+v", err)
		return err
	}

	return nil
}

func (r *PaymentRepository) ExistsPendingOrSuccessPayment(tx *gorm.DB, ticketID uuid.UUID, userID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Model(&entity.Payment{}).
		Joins("JOIN tickets ON payments.ticket_id = tickets.id").
		Where("payments.ticket_id = ? AND tickets.user_id = ? AND payments.status IN (?, ?)", ticketID, userID, entity.PaymentPending, entity.PaymentSuccess).
		Count(&count).Error
	if err != nil {
		r.Log.Warnf("Failed to check existing pending or success payment: %+v", err)
		return false, err
	}
	return count > 0, nil
}

func (r *PaymentRepository) FindByIDAndUserID(tx *gorm.DB, paymentID uuid.UUID, userID uuid.UUID) (*entity.Payment, error) {
	var payment entity.Payment
	err := tx.Joins("JOIN tickets ON payments.ticket_id = tickets.id").
		Where("payments.id = ? AND tickets.user_id = ?", paymentID, userID).
		First(&payment).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		r.Log.Warnf("Failed to find payment by ID and user ID: %+v", err)
		return nil, err
	}
	return &payment, nil
}

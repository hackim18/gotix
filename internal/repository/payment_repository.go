package repository

import (
	"github.com/hackim18/gotix/internal/entity"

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

func (r *PaymentRepository) CreatePayment(tx *gorm.DB, ticketID uuid.UUID, amount float64, paymentUrl string, orderID uuid.UUID) error {
	payment := entity.Payment{
		ID:         orderID,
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

func (r *PaymentRepository) FindAllByUserID(tx *gorm.DB, userID uuid.UUID) ([]entity.Payment, error) {
	var payments []entity.Payment
	err := tx.Joins("JOIN tickets ON payments.ticket_id = tickets.id").
		Where("tickets.user_id = ?", userID).
		Preload("Ticket.Seat.Schedule.Movie").
		Find(&payments).Error
	if err != nil {
		r.Log.Warnf("Failed to find payments by user ID: %+v", err)
		return nil, err
	}
	return payments, nil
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

func (r *PaymentRepository) ExistsPendingPayment(tx *gorm.DB, ticketID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Model(&entity.Payment{}).
		Where("ticket_id = ? AND status = ?", ticketID, entity.PaymentPending).
		Count(&count).Error
	if err != nil {
		r.Log.Warnf("Failed to check pending payment: %+v", err)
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

func (r *PaymentRepository) UpdatePaymentStatus(tx *gorm.DB, paymentID uuid.UUID, status entity.PaymentStatus, transactionID string, PaymentType string) error {
	updates := map[string]any{
		"status": status,
	}
	if transactionID != "" {
		updates["transaction_id"] = transactionID
	}
	if status == entity.PaymentSuccess {
		updates["paid_at"] = gorm.Expr("NOW()")
	}
	if PaymentType != "" {
		updates["payment_method"] = PaymentType
	}

	if err := tx.Model(&entity.Payment{}).Where("id = ?", paymentID).Updates(updates).Error; err != nil {
		r.Log.Warnf("Failed to update payment status: %+v", err)
		return err
	}

	return nil
}

func (r *PaymentRepository) GetSummaryReport(tx *gorm.DB) (int, float64, error) {
	var totalPayments int64
	var totalRevenue float64

	err := tx.Model(&entity.Payment{}).
		Select("COUNT(*), COALESCE(SUM(amount), 0)").
		Where("status = ?", entity.PaymentSuccess).
		Row().Scan(&totalPayments, &totalRevenue)
	if err != nil {
		r.Log.Warnf("Failed to get summary report: %+v", err)
		return 0, 0, err
	}

	return int(totalPayments), totalRevenue, nil
}

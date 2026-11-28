package repository

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type TicketRepository struct {
	Repository[entity.Ticket]
	Log *logrus.Logger
}

func NewTicketRepository(log *logrus.Logger) *TicketRepository {
	return &TicketRepository{
		Log: log,
	}
}

func (r *TicketRepository) FindAllByUserIDWithPagination(tx any, userID uuid.UUID, request *model.GetAllTicketsRequest) ([]entity.Ticket, int64, error) {
	var tickets []entity.Ticket
	var total int64

	query := tx.(*gorm.DB).Model(&entity.Ticket{}).Where("user_id = ?", userID)

	if request.Status != nil {
		query = query.Where("status = ?", *request.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		r.Log.Warnf("Failed to count tickets: %+v", err)
		return nil, 0, err
	}

	if err := query.
		Preload("Seat.Schedule.Movie").
		Limit(request.Size).
		Offset((request.Page - 1) * request.Size).
		Find(&tickets).Error; err != nil {
		r.Log.Warnf("Failed to find tickets: %+v", err)
		return nil, 0, err
	}

	return tickets, total, nil
}

func (r *TicketRepository) FindByIDAndUserID(tx any, ticketID, userID uuid.UUID) (*entity.Ticket, error) {
	var ticket entity.Ticket

	if err := tx.(*gorm.DB).Model(&entity.Ticket{}).
		Preload("Seat.Schedule.Movie").
		Where("id = ? AND user_id = ?", ticketID, userID).
		First(&ticket).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		r.Log.Warnf("Failed to find ticket by id and user id: %+v", err)
		return nil, err
	}

	return &ticket, nil
}

// UpdateTicketStatusFrom changes the status only while the ticket still has the expected one and reports whether it did.
func (r *TicketRepository) UpdateTicketStatusFrom(tx *gorm.DB, ticketID uuid.UUID, from, to entity.TicketStatus) (bool, error) {
	result := tx.Model(&entity.Ticket{}).
		Where("id = ? AND status = ?", ticketID, from).
		Update("status", to)
	if result.Error != nil {
		r.Log.Warnf("Failed to update ticket status: %+v", result.Error)
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (r *TicketRepository) UpdateTicketStatus(tx any, ticketID uuid.UUID, status entity.TicketStatus) error {
	if err := tx.(*gorm.DB).Model(&entity.Ticket{}).
		Where("id = ?", ticketID).
		Update("status", status).Error; err != nil {
		r.Log.Warnf("Failed to update ticket status: %+v", err)
		return err
	}
	return nil
}

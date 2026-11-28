package usecase

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/model/converter"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type TicketUseCase struct {
	DB                *gorm.DB
	Log               *logrus.Logger
	Validate          *validator.Validate
	TicketRepository  *repository.TicketRepository
	SeatRepository    *repository.SeatRepository
	PaymentRepository *repository.PaymentRepository
}

func NewTicketUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, ticketRepository *repository.TicketRepository, seatRepository *repository.SeatRepository, paymentRepository *repository.PaymentRepository) *TicketUseCase {
	return &TicketUseCase{
		DB:                db,
		Log:               log,
		Validate:          validate,
		TicketRepository:  ticketRepository,
		SeatRepository:    seatRepository,
		PaymentRepository: paymentRepository,
	}
}

func (c *TicketUseCase) GetAll(ctx *gin.Context, userID uuid.UUID, request *model.GetAllTicketsRequest) ([]model.TicketResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	tickets, total, err := c.TicketRepository.FindAllByUserIDWithPagination(tx, userID, request)
	if err != nil {
		c.Log.Warnf("Failed to get tickets: %+v", err)
		return nil, 0, utils.Error(constants.ErrGetTickets, http.StatusInternalServerError, err)
	}
	if len(tickets) == 0 {
		return nil, 0, utils.Error(constants.ErrNoTicketsFound, http.StatusNotFound, nil)
	}

	return converter.TicketsToTicketResponses(tickets), total, nil
}

func (c *TicketUseCase) GetByID(ctx *gin.Context, userID, ticketID uuid.UUID) (*model.TicketResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	ticket, err := c.TicketRepository.FindByIDAndUserID(tx, ticketID, userID)
	if err != nil {
		c.Log.Warnf("Failed to get ticket by id: %+v", err)
		return nil, utils.Error(constants.ErrGetTicketByID, http.StatusInternalServerError, err)
	}
	if ticket == nil {
		return nil, utils.Error(constants.ErrTicketNotFound, http.StatusNotFound, nil)
	}

	return converter.TicketToTicketResponse(ticket), nil
}

func (c *TicketUseCase) Create(ctx *gin.Context, userID uuid.UUID, request *model.CreateTicketRequest) (uuid.UUID, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	claimed, err := c.SeatRepository.ClaimSeat(tx, request.SeatID, request.ScheduleID)
	if err != nil {
		c.Log.Warnf("Failed to claim seat: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}
	if !claimed {
		return uuid.Nil, utils.Error(constants.ErrSeatNotAvailable, http.StatusNotFound, nil)
	}

	ticket := &entity.Ticket{
		ScheduleID: request.ScheduleID,
		UserID:     userID,
		SeatID:     request.SeatID,
		Status:     entity.TicketReserved,
	}

	err = c.TicketRepository.Create(tx, ticket)
	if err != nil {
		c.Log.Warnf("Failed to create ticket: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}

	return ticket.ID, nil
}

func (c *TicketUseCase) Cancel(ctx *gin.Context, userID, ticketID uuid.UUID) error {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	ticket, err := c.TicketRepository.FindByIDAndUserID(tx, ticketID, userID)
	if err != nil {
		c.Log.Warnf("Failed to get ticket by id: %+v", err)
		return utils.Error(constants.ErrGetTicketByID, http.StatusInternalServerError, err)
	}
	if ticket == nil {
		return utils.Error(constants.ErrTicketNotFound, http.StatusNotFound, nil)
	}
	if ticket.Status == entity.TicketCancelled {
		return utils.Error(constants.ErrTicketAlreadyCancelled, http.StatusBadRequest, nil)
	}
	if ticket.Status == entity.TicketPaid {
		return utils.Error(constants.ErrCannotCancelPaidTicket, http.StatusBadRequest, nil)
	}

	// A pending payment may still settle; cancelling now would free the seat of a ticket that is about to be paid.
	pending, err := c.PaymentRepository.ExistsPendingPayment(tx, ticket.ID)
	if err != nil {
		c.Log.Warnf("Failed to check pending payment: %+v", err)
		return utils.Error(constants.ErrGetTicketByID, http.StatusInternalServerError, err)
	}
	if pending {
		return utils.Error(constants.ErrCannotCancelPendingPayment, http.StatusBadRequest, nil)
	}

	ticket.Status = entity.TicketCancelled

	err = c.TicketRepository.Update(tx, ticket)
	if err != nil {
		c.Log.Warnf("Failed to update ticket status: %+v", err)
		return utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}

	err = c.SeatRepository.UpdateSeatBookingStatus(tx, ticket.SeatID, false)
	if err != nil {
		c.Log.Warnf("Failed to update seat booking status: %+v", err)
		return utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return utils.Error(constants.ErrCreateTicket, http.StatusInternalServerError, err)
	}

	return nil
}

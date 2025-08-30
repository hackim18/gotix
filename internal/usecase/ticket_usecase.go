package usecase

import (
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type TicketUseCase struct {
	DB               *gorm.DB
	Log              *logrus.Logger
	Validate         *validator.Validate
	TicketRepository *repository.TicketRepository
}

func NewTicketUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, ticketRepository *repository.TicketRepository) *TicketUseCase {
	return &TicketUseCase{
		DB:               db,
		Log:              log,
		Validate:         validate,
		TicketRepository: ticketRepository,
	}
}

func (c *TicketUseCase) GetAll(ctx *gin.Context, userID uuid.UUID, request *model.GetAllTicketsRequest) ([]model.TicketResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	tickets, total, err := c.TicketRepository.FindAllByUserIDWithPagination(tx, userID, request)
	if err != nil {
		c.Log.Warnf("Failed to get tickets: %+v", err)
		return nil, 0, err
	}
	if len(tickets) == 0 {
		return nil, 0, nil
	}

	return converter.TicketsToTicketResponses(tickets), total, nil
}

func (c *TicketUseCase) GetByID(ctx *gin.Context, userID, ticketID uuid.UUID) (*model.TicketResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	ticket, err := c.TicketRepository.FindByIDAndUserID(tx, ticketID, userID)
	if err != nil {
		c.Log.Warnf("Failed to get ticket by id: %+v", err)
		return nil, err
	}
	if ticket == nil {
		return nil, nil
	}

	return converter.TicketToTicketResponse(ticket), nil
}

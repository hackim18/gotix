package usecase

import (
	"gotix/internal/constants"
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"
	"gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type SeatUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	SeatRepository *repository.SeatRepository
}

func NewSeatUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, seatRepository *repository.SeatRepository) *SeatUseCase {
	return &SeatUseCase{
		DB:             db,
		Log:            log,
		Validate:       validate,
		SeatRepository: seatRepository,
	}
}

func (c *SeatUseCase) GetSeatsByScheduleID(ctx *gin.Context, scheduleID string) ([]model.SeatResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	seats, err := c.SeatRepository.GetSeatsByScheduleID(tx, scheduleID)
	if err != nil {
		c.Log.Warnf("Failed to get seats by schedule id: %+v", err)
		return nil, utils.Error(constants.ErrGetSeats, http.StatusInternalServerError, err)
	}
	if len(seats) == 0 {
		return nil, utils.Error(constants.ErrNoSeatsFound, http.StatusNotFound, nil)
	}

	return converter.SeatsToSeatResponses(seats), nil
}

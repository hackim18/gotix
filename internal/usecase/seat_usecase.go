package usecase

import (
	"fmt"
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

type SeatUseCase struct {
	DB                 *gorm.DB
	Log                *logrus.Logger
	Validate           *validator.Validate
	SeatRepository     *repository.SeatRepository
	ScheduleRepository *repository.ScheduleRepository
}

func NewSeatUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, seatRepository *repository.SeatRepository, scheduleRepository *repository.ScheduleRepository) *SeatUseCase {
	return &SeatUseCase{
		DB:                 db,
		Log:                log,
		Validate:           validate,
		SeatRepository:     seatRepository,
		ScheduleRepository: scheduleRepository,
	}
}

func (c *SeatUseCase) GetSeatsByScheduleID(ctx *gin.Context, scheduleID uuid.UUID) ([]model.SeatResponse, error) {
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

func (c *SeatUseCase) GenerateSeats(ctx *gin.Context, scheduleID uuid.UUID, request *model.GenerateSeatsRequest) ([]model.SeatResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	seats, err := c.SeatRepository.GetSeatsByScheduleID(tx, scheduleID)
	if err != nil {
		c.Log.Warnf("Failed to get seats by schedule id: %+v", err)
		return nil, utils.Error(constants.ErrGetSeats, http.StatusInternalServerError, err)
	}
	if len(seats) > 0 {
		return nil, utils.Error("Seats already generated for this schedule", http.StatusBadRequest, nil)
	}

	var newSeats []model.Seat
	for row := range request.Rows {
		rowLetter := string(rune('A' + row))
		for col := 1; col <= request.Columns; col++ {
			seatNumber := fmt.Sprintf("%s%02d", rowLetter, col)

			newSeat := model.Seat{
				ScheduleID: scheduleID,
				SeatNumber: seatNumber,
				IsBooked:   false,
			}
			newSeats = append(newSeats, newSeat)
		}
	}

	entitySeats := converter.ModelSeatsToEntitySeats(newSeats)

	err = c.SeatRepository.CreateSeats(tx, entitySeats)
	if err != nil {
		c.Log.Warnf("Failed to create seats: %+v", err)
		return nil, utils.Error(constants.ErrCreateSeats, http.StatusInternalServerError, err)
	}

	err = c.ScheduleRepository.UpdateCapacity(tx, scheduleID, len(entitySeats))
	if err != nil {
		c.Log.Warnf("Failed to update schedule capacity: %+v", err)
		return nil, utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}

	seats, err = c.SeatRepository.GetSeatsByScheduleID(tx, scheduleID)
	if err != nil {
		c.Log.Warnf("Failed to get seats by schedule id: %+v", err)
		return nil, utils.Error(constants.ErrGetSeats, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return converter.SeatsToSeatResponses(seats), nil
}

func (c *SeatUseCase) DeleteSeatsByScheduleID(ctx *gin.Context, scheduleID uuid.UUID) error {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.SeatRepository.DeleteByScheduleID(tx, scheduleID); err != nil {
		c.Log.Warnf("Failed to delete seats by schedule id: %+v", err)
		return utils.Error(constants.ErrDeleteSeats, http.StatusInternalServerError, err)
	}

	if err := c.ScheduleRepository.UpdateCapacity(tx, scheduleID, 0); err != nil {
		c.Log.Warnf("Failed to update schedule capacity: %+v", err)
		return utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return nil
}

func (c *SeatUseCase) DeleteSeatByID(ctx *gin.Context, seatID string) error {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	seat := new(entity.Seat)
	if err := c.SeatRepository.FindById(tx, seat, seatID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.Error(constants.ErrNoSeatsFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return utils.Error(constants.ErrGetSeats, http.StatusInternalServerError, err)
	}

	if err := c.SeatRepository.Delete(tx, seat); err != nil {
		c.Log.Warnf("Failed to delete seat by id: %+v", err)
		return utils.Error(constants.ErrDeleteSeats, http.StatusInternalServerError, err)
	}

	if err := c.ScheduleRepository.IncreaseOrDecreaseCapacity(tx, seat.ScheduleID, -1); err != nil {
		c.Log.Warnf("Failed to update schedule capacity: %+v", err)
		return utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return nil
}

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

type ScheduleUseCase struct {
	DB                 *gorm.DB
	Log                *logrus.Logger
	Validate           *validator.Validate
	ScheduleRepository *repository.ScheduleRepository
	MovieUseCase       *MovieUseCase
}

func NewScheduleUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, movieUseCase *MovieUseCase, scheduleRepository *repository.ScheduleRepository) *ScheduleUseCase {
	return &ScheduleUseCase{
		DB:                 db,
		Log:                log,
		Validate:           validate,
		MovieUseCase:       movieUseCase,
		ScheduleRepository: scheduleRepository,
	}
}

func (c *ScheduleUseCase) FindSchedules(ctx *gin.Context, request *model.GetSchedulesRequest) ([]model.ScheduleResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	schedules, total, err := c.ScheduleRepository.FindSchedules(tx, request)
	if err != nil {
		c.Log.Warnf("Failed to get schedules: %+v", err)
		return nil, 0, utils.Error(constants.ErrGetSchedules, http.StatusInternalServerError, err)
	}
	if len(schedules) == 0 {
		return nil, 0, nil
	}

	return converter.SchedulesToScheduleResponses(schedules), total, nil
}

func (c *ScheduleUseCase) GetScheduleByID(ctx *gin.Context, id uuid.UUID) (*model.ScheduleResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	schedule := new(entity.Schedule)
	if err := c.ScheduleRepository.FindById(tx, schedule, id, "Movie"); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get schedule by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetScheduleByID, http.StatusInternalServerError, err)
	}

	return converter.ScheduleToScheduleResponse(schedule), nil
}

func (c *ScheduleUseCase) CreateSchedule(ctx *gin.Context, request *model.ScheduleRequest) (*model.ScheduleResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	schedule := &entity.Schedule{
		MovieID:    request.MovieID,
		StudioName: request.StudioName,
		ShowTime:   request.ShowTime,
		Capacity:   request.Capacity,
		Price:      request.Price,
		Status:     entity.StatusActive,
	}

	movie, err := c.MovieUseCase.GetByID(ctx, request.MovieID)
	if err != nil {
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetMovies, http.StatusInternalServerError, err)
	}
	if movie == nil {
		c.Log.Infof("Movie with ID %s not found", request.MovieID)
		return nil, utils.Error(constants.ErrNoMoviesFound, http.StatusNotFound, nil)
	}

	total, err := c.ScheduleRepository.CountByCondition(tx, "show_time = ? AND studio_name = ?", request.ShowTime, request.StudioName)
	if err != nil {
		c.Log.Warnf("Failed to count schedule by condition: %+v", err)
		return nil, utils.Error(constants.ErrCreateSchedule, http.StatusInternalServerError, err)
	}
	if total > 0 {
		c.Log.Infof("Schedule already exists for show_time %s and studio_name %s", request.ShowTime, request.StudioName)
		return nil, utils.Error(constants.ErrScheduleConflict, http.StatusConflict, nil)
	}

	if err := c.ScheduleRepository.Create(tx, schedule); err != nil {
		c.Log.Warnf("Failed to create schedule: %+v", err)
		return nil, utils.Error(constants.ErrCreateSchedule, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCreateSchedule, http.StatusInternalServerError, err)
	}

	return converter.ScheduleToScheduleResponse(schedule), nil
}

func (c *ScheduleUseCase) UpdateSchedule(ctx *gin.Context, id uuid.UUID, request *model.ScheduleRequest) (*model.ScheduleResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	schedule := new(entity.Schedule)
	if err := c.ScheduleRepository.FindById(tx, schedule, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get schedule by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetScheduleByID, http.StatusInternalServerError, err)
	}

	movie, err := c.MovieUseCase.GetByID(ctx, request.MovieID)
	if err != nil {
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetMovies, http.StatusInternalServerError, err)
	}
	if movie == nil {
		c.Log.Infof("Movie with ID %s not found", request.MovieID)
		return nil, utils.Error(constants.ErrNoMoviesFound, http.StatusNotFound, nil)
	}

	schedule.MovieID = request.MovieID
	schedule.StudioName = request.StudioName
	schedule.ShowTime = request.ShowTime
	schedule.Capacity = request.Capacity
	schedule.Price = request.Price

	total, err := c.ScheduleRepository.CountByCondition(tx, "show_time = ? AND studio_name = ? AND id <> ?", request.ShowTime, request.StudioName, id)
	if err != nil {
		c.Log.Warnf("Failed to count schedule by condition: %+v", err)
		return nil, utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}
	if total > 0 {
		c.Log.Infof("Schedule already exists for show_time %s and studio_name %s", request.ShowTime, request.StudioName)
		return nil, utils.Error(constants.ErrScheduleConflict, http.StatusConflict, nil)
	}

	if err := c.ScheduleRepository.Update(tx, schedule); err != nil {
		c.Log.Warnf("Failed to update schedule: %+v", err)
		return nil, utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrUpdateSchedule, http.StatusInternalServerError, err)
	}

	return converter.ScheduleToScheduleResponse(schedule), nil
}

func (c *ScheduleUseCase) DeleteSchedule(ctx *gin.Context, id uuid.UUID) (uuid.UUID, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	schedule := new(entity.Schedule)
	if err := c.ScheduleRepository.FindById(tx, schedule, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return uuid.Nil, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get schedule by ID: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrGetScheduleByID, http.StatusInternalServerError, err)
	}

	if err := c.ScheduleRepository.Delete(tx, schedule); err != nil {
		c.Log.Warnf("Failed to delete schedule: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrDeleteSchedule, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrDeleteSchedule, http.StatusInternalServerError, err)
	}

	return schedule.ID, nil
}

func (c *ScheduleUseCase) GetScheduleReport(ctx *gin.Context, scheduleID uuid.UUID) (*model.ScheduleReportResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	scheduleReport, err := c.ScheduleRepository.GetScheduleReport(tx, scheduleID)
	if err != nil {
		c.Log.Warnf("Failed to get schedule report: %+v", err)
		return nil, utils.Error(constants.ErrGetScheduleReport, http.StatusInternalServerError, err)
	}
	if scheduleReport == nil {
		return nil, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil)
	}

	if scheduleReport.Capacity > 0 {
		rate := float64(scheduleReport.TicketSold) / float64(scheduleReport.Capacity) * 100
		scheduleReport.OccupancyRate = fmt.Sprintf("%.0f%%", rate)
	} else {
		scheduleReport.OccupancyRate = "0%"
	}

	return scheduleReport, nil
}

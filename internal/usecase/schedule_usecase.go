package usecase

import (
	"gotix/internal/constants"
	"gotix/internal/entity"
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"
	"gotix/internal/utils"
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
}

func NewScheduleUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, scheduleRepository *repository.ScheduleRepository) *ScheduleUseCase {
	return &ScheduleUseCase{
		DB:                 db,
		Log:                log,
		Validate:           validate,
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

	movie := new(entity.Schedule)
	if err := c.ScheduleRepository.FindById(tx, movie, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		c.Log.Warnf("Failed to get schedule by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetScheduleByID, http.StatusInternalServerError, err)
	}

	return converter.ScheduleToScheduleResponse(movie), nil
}

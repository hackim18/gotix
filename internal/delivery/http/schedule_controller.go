package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ScheduleController struct {
	Log             *logrus.Logger
	ScheduleUseCase *usecase.ScheduleUseCase
	Validate        *validator.Validate
}

func NewScheduleController(scheduleUseCase *usecase.ScheduleUseCase, log *logrus.Logger, validate *validator.Validate) *ScheduleController {
	return &ScheduleController{
		Log:             log,
		ScheduleUseCase: scheduleUseCase,
		Validate:        validate,
	}
}

func (c *ScheduleController) GetSchedules(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))
	movieID, _ := uuid.Parse(ctx.Query("movie_id"))

	request := &model.GetSchedulesRequest{
		Page:    page,
		Size:    size,
		MovieID: movieID,
		Date:    ctx.Query("date"),
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, total, err := c.ScheduleUseCase.FindSchedules(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to get schedules: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrGetSchedules, http.StatusInternalServerError, err))
		return
	}
	if response == nil {
		c.Log.Info("No schedules found")
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrNoSchedulesFound, http.StatusNotFound, nil))
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	pagination := model.PageMetadata{
		CurrentPage: page,
		PageSize:    size,
		TotalPage:   int64(totalPages),
		TotalItem:   total,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}

	res := utils.SuccessWithPaginationResponse(ctx, http.StatusOK, constants.SchedulesFetched, response, pagination)
	ctx.JSON(res.StatusCode, res)
}

func (c *ScheduleController) GetScheduleByID(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	schedule, err := c.ScheduleUseCase.GetScheduleByID(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get schedule by ID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrGetScheduleByID, http.StatusInternalServerError, err))
		return
	}
	if schedule == nil {
		c.Log.Infof("Schedule not found with ID: %s", uuidID)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ScheduleFetched, schedule)
	ctx.JSON(res.StatusCode, res)
}

func (c *ScheduleController) CreateSchedule(ctx *gin.Context) {
	request := new(model.ScheduleRequest)
	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, err := c.ScheduleUseCase.CreateSchedule(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to create schedule: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.ScheduleCreated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *ScheduleController) UpdateSchedule(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	request := new(model.ScheduleRequest)
	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, err := c.ScheduleUseCase.UpdateSchedule(ctx, uuidID, request)
	if err != nil {
		c.Log.Warnf("Failed to update schedule: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}
	if response == nil {
		c.Log.Infof("Schedule not found with ID: %s", id)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ScheduleUpdated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *ScheduleController) DeleteSchedule(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	deletedID, err := c.ScheduleUseCase.DeleteSchedule(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to delete schedule: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}
	if deletedID == uuid.Nil {
		c.Log.Infof("Schedule not found with ID: %s", id)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrScheduleNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ScheduleDeleted, gin.H{"schedule_id": deletedID})
	ctx.JSON(res.StatusCode, res)
}

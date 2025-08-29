package http

import (
	"gotix/internal/constants"
	"gotix/internal/model"
	"gotix/internal/usecase"
	"gotix/internal/utils"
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
	page, _ := strconv.Atoi(ctx.Query("page"))
	size, _ := strconv.Atoi(ctx.Query("size"))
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

	response, err := c.ScheduleUseCase.FindSchedules(ctx, request)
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

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SchedulesFetched, response)
	ctx.JSON(res.StatusCode, res)
}

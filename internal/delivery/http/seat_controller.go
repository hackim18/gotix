package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type SeatController struct {
	Log         *logrus.Logger
	SeatUseCase *usecase.SeatUseCase
	Validate    *validator.Validate
}

func NewSeatController(seatUseCase *usecase.SeatUseCase, log *logrus.Logger, validate *validator.Validate) *SeatController {
	return &SeatController{
		Log:         log,
		SeatUseCase: seatUseCase,
		Validate:    validate,
	}
}

func (c *SeatController) GetSeatsByScheduleID(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	seats, err := c.SeatUseCase.GetSeatsByScheduleID(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get seats by schedule id: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SeatsFetched, seats)
	ctx.JSON(res.StatusCode, res)
}

func (c *SeatController) GenerateSeats(ctx *gin.Context) {
	id := ctx.Param("id")
	request := new(model.GenerateSeatsRequest)
	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation error: %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	response, err := c.SeatUseCase.GenerateSeats(ctx, uuidID, request)
	if err != nil {
		c.Log.Warnf("Failed to generate seats: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.SeatsGenerated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *SeatController) DeleteSeatsByScheduleID(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	err = c.SeatUseCase.DeleteSeatsByScheduleID(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to delete seats by schedule id: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SeatsDeleted, gin.H{"schedule_id": id})
	ctx.JSON(res.StatusCode, res)
}

func (c *SeatController) DeleteSeatByID(ctx *gin.Context) {
	id := ctx.Param("id")
	err := c.SeatUseCase.DeleteSeatByID(ctx, id)
	if err != nil {
		c.Log.Warnf("Failed to delete seat by id: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SeatDeleted, gin.H{"seat_id": id})
	ctx.JSON(res.StatusCode, res)
}

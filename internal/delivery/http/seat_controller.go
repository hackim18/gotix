package http

import (
	"gotix/internal/constants"
	"gotix/internal/usecase"
	"gotix/internal/utils"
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
	seats, err := c.SeatUseCase.GetSeatsByScheduleID(ctx, id)
	if err != nil {
		c.Log.Warnf("Failed to get seats by schedule id: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SeatsFetched, seats)
	ctx.JSON(res.StatusCode, res)
}

package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type ReportController struct {
	Log             *logrus.Logger
	Validate        *validator.Validate
	PaymentUseCase  *usecase.PaymentUseCase
	MovieUseCase    *usecase.MovieUseCase
	ScheduleUseCase *usecase.ScheduleUseCase
}

func NewReportController(log *logrus.Logger, validate *validator.Validate, paymentUseCase *usecase.PaymentUseCase, movieUseCase *usecase.MovieUseCase, scheduleUseCase *usecase.ScheduleUseCase) *ReportController {
	return &ReportController{
		Log:             log,
		Validate:        validate,
		PaymentUseCase:  paymentUseCase,
		MovieUseCase:    movieUseCase,
		ScheduleUseCase: scheduleUseCase,
	}
}

func (c *ReportController) GetSummaryReport(ctx *gin.Context) {
	response, err := c.PaymentUseCase.GetSummaryReport(ctx)
	if err != nil {
		c.Log.Warnf("Failed to get summary report: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SuccessSummaryReport, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *ReportController) GetMovieReport(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	response, err := c.MovieUseCase.GetMovieReport(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get movie report: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MovieReportSuccess, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *ReportController) GetScheduleReport(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	response, err := c.ScheduleUseCase.GetScheduleReport(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get schedule report: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.ScheduleReportSuccess, response)
	ctx.JSON(res.StatusCode, res)
}

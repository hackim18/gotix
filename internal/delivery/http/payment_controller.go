package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/delivery/http/middleware"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type PaymentController struct {
	Log            *logrus.Logger
	PaymentUseCase *usecase.PaymentUseCase
	Validate       *validator.Validate
}

func NewPaymentController(paymentUseCase *usecase.PaymentUseCase, log *logrus.Logger, validate *validator.Validate) *PaymentController {
	return &PaymentController{
		Log:            log,
		PaymentUseCase: paymentUseCase,
		Validate:       validate,
	}
}

func (c *PaymentController) PayTicket(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	auth := middleware.GetUser(ctx)

	response, err := c.PaymentUseCase.PayTicket(ctx, auth, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to pay ticket: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.TicketPaidPending, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *PaymentController) GetAllPayments(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	response, err := c.PaymentUseCase.GetAllPayments(ctx, auth.UserID)
	if err != nil {
		c.Log.Warnf("Failed to get all payments: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.PaymentsFetched, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *PaymentController) GetPaymentByID(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	auth := middleware.GetUser(ctx)

	response, err := c.PaymentUseCase.GetPaymentByID(ctx, auth.UserID, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get payment by ID: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.PaymentFetched, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *PaymentController) PaymentCallback(ctx *gin.Context) {
	request := new(model.PaymentCallbackRequest)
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

	response, err := c.PaymentUseCase.PaymentCallback(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to process payment callback: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.PaymentCallbackProcessed, response)
	ctx.JSON(res.StatusCode, res)
}

package http

import (
	"gotix/internal/constants"
	"gotix/internal/delivery/http/middleware"
	"gotix/internal/usecase"
	"gotix/internal/utils"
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

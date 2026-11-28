package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/delivery/http/middleware"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type TicketController struct {
	Log           *logrus.Logger
	TicketUseCase *usecase.TicketUseCase
	Validate      *validator.Validate
}

func NewTicketController(ticketUseCase *usecase.TicketUseCase, log *logrus.Logger, validate *validator.Validate) *TicketController {
	return &TicketController{
		Log:           log,
		TicketUseCase: ticketUseCase,
		Validate:      validate,
	}
}

func (c *TicketController) GetAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))
	status := ctx.Query("status")
	reques := &model.GetAllTicketsRequest{
		Page: page,
		Size: size,
	}
	if status != "" {
		reques.Status = &status
	}

	auth := middleware.GetUser(ctx)

	response, total, err := c.TicketUseCase.GetAll(ctx, auth.UserID, reques)
	if err != nil {
		c.Log.Warnf("Failed to get tickets: %+v", err)
		utils.HandleHTTPError(ctx, err)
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

	res := utils.SuccessWithPaginationResponse(ctx, http.StatusOK, constants.TicketsFetched, response, pagination)
	ctx.JSON(res.StatusCode, res)
}

func (c *TicketController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	auth := middleware.GetUser(ctx)

	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	ticket, err := c.TicketUseCase.GetByID(ctx, auth.UserID, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get ticket by ID: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.TicketFetched, ticket)
	ctx.JSON(res.StatusCode, res)
}

func (c *TicketController) Create(ctx *gin.Context) {
	request := new(model.CreateTicketRequest)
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

	auth := middleware.GetUser(ctx)

	ticketID, err := c.TicketUseCase.Create(ctx, auth.UserID, request)
	if err != nil {
		c.Log.Warnf("Failed to create ticket: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.TicketCreated, gin.H{"ticket_id": ticketID})
	ctx.JSON(res.StatusCode, res)
}

func (c *TicketController) CancelTicket(ctx *gin.Context) {
	id := ctx.Param("id")
	auth := middleware.GetUser(ctx)

	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	err = c.TicketUseCase.Cancel(ctx, auth.UserID, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to cancel ticket: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.TicketCanceled, gin.H{"ticket_id": uuidID})
	ctx.JSON(res.StatusCode, res)
}

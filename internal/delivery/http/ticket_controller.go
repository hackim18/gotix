package http

import (
	"gotix/internal/constants"
	"gotix/internal/delivery/http/middleware"
	"gotix/internal/model"
	"gotix/internal/usecase"
	"gotix/internal/utils"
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

	res := utils.SuccessWithPaginationResponse(ctx, http.StatusOK, "Tickets fetched successfully", response, pagination)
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

	res := utils.SuccessResponse(ctx, http.StatusOK, "Ticket fetched successfully", ticket)
	ctx.JSON(res.StatusCode, res)
}

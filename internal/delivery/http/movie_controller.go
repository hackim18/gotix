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

type MovieController struct {
	Log          *logrus.Logger
	MovieUseCase *usecase.MovieUseCase
	Validate     *validator.Validate
}

func NewMovieController(movieUseCase *usecase.MovieUseCase, log *logrus.Logger, validate *validator.Validate) *MovieController {
	return &MovieController{
		Log:          log,
		MovieUseCase: movieUseCase,
		Validate:     validate,
	}
}

func (c *MovieController) GetAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))
	request := &model.GetAllMoviesRequest{
		Page: page,
		Size: size,
	}

	response, total, err := c.MovieUseCase.GetAll(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to get movies: %+v", err)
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

	res := utils.SuccessWithPaginationResponse(ctx, http.StatusOK, constants.MoviesFetched, response, pagination)
	ctx.JSON(res.StatusCode, res)
}

func (c *MovieController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	response, err := c.MovieUseCase.GetByID(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrGetMovieByID, http.StatusInternalServerError, err))
		return
	}
	if response == nil {
		c.Log.Infof("Movie not found with ID: %s", id)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MovieFetched, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *MovieController) Create(ctx *gin.Context) {
	request := new(model.MovieRequest)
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

	response, err := c.MovieUseCase.Create(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to create movie: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.MovieCreated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *MovieController) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}
	request := new(model.MovieRequest)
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

	response, err := c.MovieUseCase.Update(ctx, uuidID, request)
	if err != nil {
		c.Log.Warnf("Failed to update movie: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}
	if response == nil {
		c.Log.Infof("Movie not found with ID: %s", id)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MovieUpdated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *MovieController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	uuidID, err := utils.ParseUUID(id)
	if err != nil {
		c.Log.Warnf("Invalid UUID: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrInvalidIDFormat, http.StatusBadRequest, err))
		return
	}

	deletedID, err := c.MovieUseCase.Delete(ctx, uuidID)
	if err != nil {
		c.Log.Warnf("Failed to delete movie: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}
	if deletedID == uuid.Nil {
		c.Log.Infof("Movie not found with ID: %s", uuidID)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MovieDeleted, gin.H{"movie_id": deletedID})
	ctx.JSON(res.StatusCode, res)
}

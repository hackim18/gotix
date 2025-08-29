package http

import (
	"gotix/internal/constants"
	"gotix/internal/delivery/http/middleware"
	"gotix/internal/entity"
	"gotix/internal/model"
	"gotix/internal/usecase"
	"gotix/internal/utils"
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
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrGetMovies, http.StatusInternalServerError, err))
		return
	}
	if response == nil {
		c.Log.Info("No movies found")
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrNoMoviesFound, http.StatusNotFound, nil))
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

	response, err := c.MovieUseCase.GetByID(ctx, id)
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
	auth := middleware.GetUser(ctx)
	if auth.Role != entity.RoleAdmin {
		c.Log.Warnf("Unauthorized access by user ID: %s with role: %s", auth.UserID, auth.Role)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrUnauthorized, http.StatusUnauthorized, nil))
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

	response, err := c.MovieUseCase.Create(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to create movie: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrCreateMovie, http.StatusInternalServerError, err))
		return
	}
	if response == nil {
		c.Log.Warn("Movie creation returned nil response")
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrMovieAlreadyExists, http.StatusConflict, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.MovieCreated, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *MovieController) Update(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)
	if auth.Role != entity.RoleAdmin {
		c.Log.Warnf("Unauthorized access by user ID: %s with role: %s", auth.UserID, auth.Role)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrUnauthorized, http.StatusUnauthorized, nil))
		return
	}

	id := ctx.Param("id")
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

	response, err := c.MovieUseCase.Update(ctx, id, request)
	if err != nil {
		c.Log.Warnf("Failed to update movie: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrUpdateMovie, http.StatusInternalServerError, err))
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
	auth := middleware.GetUser(ctx)
	if auth.Role != entity.RoleAdmin {
		c.Log.Warnf("Unauthorized access by user ID: %s with role: %s", auth.UserID, auth.Role)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrUnauthorized, http.StatusUnauthorized, nil))
		return
	}

	idStr := ctx.Param("id")

	deletedID, err := c.MovieUseCase.Delete(ctx, idStr)
	if err != nil {
		c.Log.Warnf("Failed to delete movie: %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrDeleteMovie, http.StatusInternalServerError, err))
		return
	}
	if deletedID == uuid.Nil {
		c.Log.Infof("Movie not found with ID: %s", idStr)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MovieDeleted, deletedID)
	ctx.JSON(res.StatusCode, res)
}

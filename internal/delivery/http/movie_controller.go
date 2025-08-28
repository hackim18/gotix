package http

import (
	"gotix/internal/constants"
	"gotix/internal/model"
	"gotix/internal/usecase"
	"gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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
	request := &model.GetAllMoviesRequest{
		Page: ctx.Query("page"),
		Size: ctx.Query("size"),
	}

	response, err := c.MovieUseCase.GetAll(ctx, request)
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

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.MoviesFetched, response)
	ctx.JSON(res.StatusCode, res)
}

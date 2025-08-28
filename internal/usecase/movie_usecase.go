package usecase

import (
	"gotix/internal/constants"
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"
	"gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MovieUseCase struct {
	DB              *gorm.DB
	Log             *logrus.Logger
	JWT             *utils.JWTHelper
	Validate        *validator.Validate
	MovieRepository *repository.MovieRepository
}

func NewMovieUsecase(db *gorm.DB, log *logrus.Logger, jwt *utils.JWTHelper, validate *validator.Validate, movieRepository *repository.MovieRepository) *MovieUseCase {
	return &MovieUseCase{
		DB:              db,
		Log:             log,
		JWT:             jwt,
		Validate:        validate,
		MovieRepository: movieRepository,
	}
}

func (c *MovieUseCase) GetAll(ctx *gin.Context, request *model.GetAllMoviesRequest) ([]model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movies, err := c.MovieRepository.FindAllWithPagination(tx, request)
	if err != nil {
		c.Log.Warnf("Failed to get movies: %+v", err)
		return nil, utils.Error(constants.ErrGetMovies, http.StatusInternalServerError, err)
	}
	if len(movies) == 0 {
		return nil, nil
	}

	return converter.MoviesToMovieResponses(movies), nil
}

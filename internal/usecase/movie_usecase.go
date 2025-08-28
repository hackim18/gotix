package usecase

import (
	"gotix/internal/constants"
	"gotix/internal/entity"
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

func (c *MovieUseCase) GetByID(ctx *gin.Context, id string) (*model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := new(entity.Movie)
	if err := c.MovieRepository.FindById(tx, movie, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetMovieByID, http.StatusInternalServerError, err)
	}

	return converter.MovieToMovieResponse(movie), nil
}

func (c *MovieUseCase) Create(ctx *gin.Context, request *model.CreateMovieRequest) (*model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := &entity.Movie{
		Title:           request.Title,
		Description:     request.Description,
		DurationMinutes: request.DurationMinutes,
		Rating:          request.Rating,
	}

	if err := c.MovieRepository.FindByCondition(tx, new(entity.Movie), "title = ?", request.Title); err == nil {
		return nil, nil
	} else if err != gorm.ErrRecordNotFound {
		c.Log.Warnf("Failed to check existing movie: %+v", err)
		return nil, utils.Error(constants.ErrCheckMovie, http.StatusInternalServerError, err)
	}

	if err := c.MovieRepository.Create(tx, movie); err != nil {
		c.Log.Warnf("Failed to create movie: %+v", err)
		return nil, utils.Error(constants.ErrCreateMovie, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCreateMovie, http.StatusInternalServerError, err)
	}

	return converter.MovieToMovieResponse(movie), nil
}

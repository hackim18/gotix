package usecase

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/model/converter"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MovieUseCase struct {
	DB              *gorm.DB
	Log             *logrus.Logger
	Validate        *validator.Validate
	MovieRepository *repository.MovieRepository
}

func NewMovieUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, movieRepository *repository.MovieRepository) *MovieUseCase {
	return &MovieUseCase{
		DB:              db,
		Log:             log,
		Validate:        validate,
		MovieRepository: movieRepository,
	}
}

func (c *MovieUseCase) GetAll(ctx *gin.Context, request *model.GetAllMoviesRequest) ([]model.MovieResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movies, total, err := c.MovieRepository.FindAllWithPagination(tx, request)
	if err != nil {
		c.Log.Warnf("Failed to get movies: %+v", err)
		return nil, 0, utils.Error(constants.ErrGetMovies, http.StatusInternalServerError, err)
	}
	if len(movies) == 0 {
		return nil, 0, utils.Error(constants.ErrNoMoviesFound, http.StatusNotFound, nil)
	}

	return converter.MoviesToMovieResponses(movies), total, nil
}

func (c *MovieUseCase) GetByID(ctx *gin.Context, id uuid.UUID) (*model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := new(entity.Movie)
	if err := c.MovieRepository.FindById(tx, movie, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, err)
		}
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetMovieByID, http.StatusInternalServerError, err)
	}

	return converter.MovieToMovieResponse(movie), nil
}

func (c *MovieUseCase) Create(ctx *gin.Context, request *model.MovieRequest) (*model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := &entity.Movie{
		Title:           request.Title,
		Description:     request.Description,
		DurationMinutes: request.DurationMinutes,
		Rating:          request.Rating,
	}

	total, err := c.MovieRepository.CountByCondition(tx, "title = ?", request.Title)
	if err != nil {
		c.Log.Warnf("Failed to check existing movie: %+v", err)
		return nil, utils.Error(constants.ErrCheckMovie, http.StatusInternalServerError, err)
	}
	if total > 0 {
		c.Log.Infof("Movie with title %s already exists", request.Title)
		return nil, utils.Error(constants.ErrMovieAlreadyExists, http.StatusConflict, nil)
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

func (c *MovieUseCase) Update(ctx *gin.Context, id uuid.UUID, request *model.MovieRequest) (*model.MovieResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := new(entity.Movie)
	if err := c.MovieRepository.FindById(tx, movie, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, err)
		}
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetMovieByID, http.StatusInternalServerError, err)
	}

	movie.Title = request.Title
	movie.Description = request.Description
	movie.DurationMinutes = request.DurationMinutes
	movie.Rating = request.Rating

	if err := c.MovieRepository.Update(tx, movie); err != nil {
		c.Log.Warnf("Failed to update movie: %+v", err)
		return nil, utils.Error(constants.ErrUpdateMovie, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrUpdateMovie, http.StatusInternalServerError, err)
	}

	return converter.MovieToMovieResponse(movie), nil
}

func (c *MovieUseCase) Delete(ctx *gin.Context, id uuid.UUID) (uuid.UUID, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	movie := new(entity.Movie)
	if err := c.MovieRepository.FindById(tx, movie, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return uuid.Nil, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get movie by ID: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrGetMovieByID, http.StatusInternalServerError, err)
	}

	if err := c.MovieRepository.Delete(tx, movie); err != nil {
		c.Log.Warnf("Failed to delete movie: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrDeleteMovie, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return uuid.Nil, utils.Error(constants.ErrDeleteMovie, http.StatusInternalServerError, err)
	}

	return movie.ID, nil
}

func (c *MovieUseCase) GetMovieReport(ctx *gin.Context, movieID uuid.UUID) (*model.MovieReportResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	report, err := c.MovieRepository.GetMovieReport(tx, movieID)
	if err != nil {
		c.Log.Warnf("Failed to get movie report: %+v", err)
		return nil, utils.Error(constants.ErrGetMovieReport, http.StatusInternalServerError, err)
	}
	if report == nil {
		return nil, utils.Error(constants.ErrMovieNotFound, http.StatusNotFound, nil)
	}

	return report, nil
}

package repository

import (
	"gotix/internal/entity"
	"gotix/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MovieRepository struct {
	Repository[entity.Movie]
	Log *logrus.Logger
}

func NewMovieRepository(log *logrus.Logger) *MovieRepository {
	return &MovieRepository{
		Log: log,
	}
}

func (r *MovieRepository) FindAllWithPagination(tx *gorm.DB, request *model.GetAllMoviesRequest) ([]entity.Movie, int64, error) {
	var movies []entity.Movie
	query := tx.Model(&entity.Movie{})
	var total int64

	if request.Page <= 0 {
		request.Page = 1
	}
	if request.Size <= 0 || request.Size > 100 {
		request.Size = 100
	}

	if err := query.Count(&total).Error; err != nil {
		r.Log.Warnf("Failed to count movies: %+v", err)
		return nil, 0, err
	}

	offset := (request.Page - 1) * request.Size

	err := query.Limit(request.Size).Offset(offset).Order("created_at desc").Find(&movies).Error
	if err != nil {
		r.Log.Warnf("Failed to find movies with pagination: %+v", err)
		return nil, 0, err
	}
	return movies, total, nil
}

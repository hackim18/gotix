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

func (r *MovieRepository) FindAllWithPagination(tx *gorm.DB, request *model.GetAllMoviesRequest) ([]entity.Movie, error) {
	var movies []entity.Movie
	query := tx.Model(&entity.Movie{})

	if request.Page <= 0 {
		request.Page = 1
	}
	if request.Size <= 0 || request.Size > 100 {
		request.Size = 100
	}

	err := query.Limit(request.Size).Offset((request.Page - 1) * request.Size).Order("created_at desc").Find(&movies).Error
	if err != nil {
		r.Log.Warnf("Failed to find movies with pagination: %+v", err)
		return nil, err
	}
	return movies, nil
}

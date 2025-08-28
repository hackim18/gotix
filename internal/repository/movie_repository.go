package repository

import (
	"fmt"
	"gotix/internal/entity"
	"gotix/internal/model"
	"strconv"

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

	if request.Page != "" && request.Size != "" {
		pageInt, err1 := strconv.Atoi(request.Page)
		sizeInt, err2 := strconv.Atoi(request.Size)
		if err1 != nil || err2 != nil {
			r.Log.Warnf("Invalid pagination parameters: page=%s, size=%s", request.Page, request.Size)
			return nil, fmt.Errorf("invalid pagination parameters")
		}
		offset := (pageInt - 1) * sizeInt
		query = query.Offset(offset).Limit(sizeInt)
	}

	if err := query.Find(&movies).Error; err != nil {
		r.Log.Warnf("Failed to find movies with pagination: %+v", err)
		return nil, err
	}

	return movies, nil
}

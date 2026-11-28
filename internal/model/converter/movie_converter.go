package converter

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
)

func MoviesToMovieResponses(movies []entity.Movie) []model.MovieResponse {
	responses := make([]model.MovieResponse, len(movies))
	for i, movie := range movies {
		responses[i] = model.MovieResponse{
			ID:              movie.ID,
			Title:           movie.Title,
			Description:     movie.Description,
			DurationMinutes: movie.DurationMinutes,
			Rating:          movie.Rating,
			CreatedAt:       movie.CreatedAt,
			UpdatedAt:       movie.UpdatedAt,
		}
	}
	return responses
}

func MovieToMovieResponse(movie *entity.Movie) *model.MovieResponse {
	return &model.MovieResponse{
		ID:              movie.ID,
		Title:           movie.Title,
		Description:     movie.Description,
		DurationMinutes: movie.DurationMinutes,
		Rating:          movie.Rating,
		CreatedAt:       movie.CreatedAt,
		UpdatedAt:       movie.UpdatedAt,
	}
}

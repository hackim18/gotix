package repository

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"

	"github.com/google/uuid"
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

func (r *MovieRepository) GetMovieReport(tx *gorm.DB, movieID uuid.UUID) (*model.MovieReportResponse, error) {
	var report model.MovieReportResponse

	err := tx.Model(&entity.Movie{}).
		Select("movies.id as movie_id, movies.title, COUNT(tickets.id) as total_tickets_sold, COALESCE(SUM(payments.amount), 0) as total_revenue").
		Joins("LEFT JOIN schedules ON schedules.movie_id = movies.id").
		Joins("LEFT JOIN seats ON seats.schedule_id = schedules.id").
		Joins("LEFT JOIN tickets ON tickets.seat_id = seats.id").
		Joins("LEFT JOIN payments ON payments.ticket_id = tickets.id AND payments.status = ?", entity.PaymentSuccess).
		Where("movies.id = ?", movieID).
		Group("movies.id").
		Scan(&report).Error
	if err != nil {
		r.Log.Warnf("Failed to get movie report: %+v", err)
		return nil, err
	}

	return &report, nil
}

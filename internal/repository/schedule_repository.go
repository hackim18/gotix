package repository

import (
	"gotix/internal/entity"
	"gotix/internal/model"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ScheduleRepository struct {
	Repository[entity.Schedule]
	Log *logrus.Logger
}

func NewScheduleRepository(log *logrus.Logger) *ScheduleRepository {
	return &ScheduleRepository{
		Log: log,
	}
}

func (r *ScheduleRepository) FindSchedules(tx *gorm.DB, request *model.GetSchedulesRequest) (*[]entity.Schedule, error) {
	var schedules []entity.Schedule
	query := tx.Model(&entity.Schedule{})

	if request.Page <= 0 {
		request.Page = 1
	}
	if request.Size <= 0 || request.Size > 100 {
		request.Size = 100
	}

	if request.MovieID != uuid.Nil {
		query = query.Where("movie_id = ?", request.MovieID)
	}
	if request.Date != "" {
		start := request.Date + " 00:00:00"
		end := request.Date + " 23:59:59"
		query = query.Where("show_time BETWEEN ? AND ?", start, end)
	}

	err := query.
		Limit(request.Size).
		Offset((request.Page - 1) * request.Size).
		Order("show_time asc").
		Find(&schedules).Error

	if err != nil {
		r.Log.Warnf("Failed to find schedules with pagination: %+v", err)
		return nil, err
	}

	if len(schedules) == 0 {
		return &[]entity.Schedule{}, nil
	}

	return &schedules, nil
}

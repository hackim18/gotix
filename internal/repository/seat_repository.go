package repository

import (
	"gotix/internal/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type SeatRepository struct {
	Repository[entity.Seat]
	Log *logrus.Logger
}

func NewSeatRepository(log *logrus.Logger) *SeatRepository {
	return &SeatRepository{
		Log: log,
	}
}

func (r *SeatRepository) GetSeatsByScheduleID(tx *gorm.DB, scheduleID string) ([]entity.Seat, error) {
	var seats []entity.Seat

	if err := tx.Model(&entity.Seat{}).
		Preload("Schedule").
		Preload("Schedule.Movie").
		Where("schedule_id = ?", scheduleID).
		Find(&seats).Error; err != nil {
		r.Log.Warnf("Failed to find seats by schedule id: %+v", err)
		return nil, err
	}

	return seats, nil
}

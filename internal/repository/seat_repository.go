package repository

import (
	"github.com/hackim18/gotix/internal/entity"

	"github.com/google/uuid"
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

func (r *SeatRepository) GetSeatsByScheduleID(tx *gorm.DB, scheduleID uuid.UUID) ([]entity.Seat, error) {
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

func (r *SeatRepository) CreateSeats(tx *gorm.DB, seats []*entity.Seat) error {
	if err := tx.Create(&seats).Error; err != nil {
		r.Log.Warnf("Failed to create seats: %+v", err)
		return err
	}

	createdSeats := make([]entity.Seat, len(seats))
	for i, seat := range seats {
		createdSeats[i] = *seat
	}

	return nil
}

func (r *SeatRepository) DeleteByScheduleID(tx *gorm.DB, scheduleID uuid.UUID) error {
	if err := tx.Where("schedule_id = ?", scheduleID).Delete(&entity.Seat{}).Error; err != nil {
		r.Log.Warnf("Failed to delete seats by schedule id: %+v", err)
		return err
	}
	return nil
}

func (r *SeatRepository) UpdateSeatBookingStatus(tx *gorm.DB, seatID uuid.UUID, isBooked bool) error {
	if err := tx.Model(&entity.Seat{}).Where("id = ?", seatID).Update("is_booked", isBooked).Error; err != nil {
		r.Log.Warnf("Failed to update seat booking status: %+v", err)
		return err
	}
	return nil
}

// ClaimSeat marks a free seat of the given schedule as booked in a single UPDATE and reports whether it did.
// The row lock taken by the UPDATE serializes concurrent bookings: only one request can flip is_booked from false.
func (r *SeatRepository) ClaimSeat(tx *gorm.DB, seatID, scheduleID uuid.UUID) (bool, error) {
	result := tx.Model(&entity.Seat{}).
		Where("id = ? AND schedule_id = ? AND is_booked = ?", seatID, scheduleID, false).
		Update("is_booked", true)
	if result.Error != nil {
		r.Log.Warnf("Failed to claim seat: %+v", result.Error)
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

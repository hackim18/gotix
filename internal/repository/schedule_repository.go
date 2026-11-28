package repository

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"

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

func (r *ScheduleRepository) FindSchedules(tx *gorm.DB, request *model.GetSchedulesRequest) ([]entity.Schedule, int64, error) {
	var schedules []entity.Schedule
	var total int64

	query := tx.Model(&entity.Schedule{}).Preload("Movie")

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

	if err := query.Count(&total).Error; err != nil {
		r.Log.Warnf("Failed to count schedules: %+v", err)
		return nil, 0, err
	}

	offset := (request.Page - 1) * request.Size

	if err := query.
		Limit(request.Size).
		Offset(offset).
		Order("show_time asc").
		Find(&schedules).Error; err != nil {
		r.Log.Warnf("Failed to find schedules with pagination: %+v", err)
		return nil, 0, err
	}

	if len(schedules) == 0 {
		return []entity.Schedule{}, total, nil
	}

	return schedules, total, nil
}

func (r *ScheduleRepository) UpdateCapacity(tx *gorm.DB, id uuid.UUID, capacity int) error {
	if err := tx.Model(&entity.Schedule{}).
		Where("id = ?", id).
		Update("capacity", capacity).Error; err != nil {
		r.Log.Warnf("Failed to update schedule capacity: %+v", err)
		return err
	}

	return nil
}

func (r *ScheduleRepository) IncreaseOrDecreaseCapacity(tx *gorm.DB, id uuid.UUID, delta int) error {
	if err := tx.Model(&entity.Schedule{}).
		Where("id = ?", id).
		Update("capacity", gorm.Expr("capacity + ?", delta)).Error; err != nil {
		r.Log.Warnf("Failed to update schedule capacity: %+v", err)
		return err
	}

	return nil
}

func (r *ScheduleRepository) GetScheduleReport(tx *gorm.DB, scheduleID uuid.UUID) (*model.ScheduleReportResponse, error) {
	var report model.ScheduleReportResponse

	err := tx.Model(&entity.Schedule{}).
		Select(`
        schedules.id as schedule_id,
        movies.title as movie_title,
        schedules.studio_name,
        schedules.show_time,
        schedules.capacity,
        COUNT(tickets.id) as ticket_sold,
        COALESCE(SUM(CASE WHEN payments.status = ? THEN payments.amount END), 0) as total_revenue
    `, entity.PaymentSuccess).
		Joins("JOIN movies ON schedules.movie_id = movies.id").
		Joins("LEFT JOIN tickets ON tickets.schedule_id = schedules.id").
		Joins("LEFT JOIN payments ON payments.ticket_id = tickets.id").
		Where("schedules.id = ?", scheduleID).
		Group("schedules.id, movies.title, schedules.studio_name, schedules.show_time, schedules.capacity").
		Scan(&report).Error

	if err != nil {
		r.Log.Warnf("Failed to get schedule report: %+v", err)
		return nil, err
	}

	if report.ScheduleID == uuid.Nil {
		return nil, nil
	}

	return &report, nil
}

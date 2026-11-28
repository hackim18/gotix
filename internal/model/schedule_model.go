package model

import (
	"github.com/hackim18/gotix/internal/entity"
	"time"

	"github.com/google/uuid"
)

type GetSchedulesRequest struct {
	Page    int       `json:"page" validate:"omitempty,numeric,min=1"`
	Size    int       `json:"size" validate:"omitempty,numeric,min=1,max=100"`
	MovieID uuid.UUID `json:"movie_id" validate:"omitempty"`
	Date    string    `form:"date" json:"date" validate:"omitempty,datetime=2006-01-02"`
}

type ScheduleResponse struct {
	ID         uuid.UUID             `json:"id"`
	MovieID    uuid.UUID             `json:"movie_id"`
	StudioName string                `json:"studio_name"`
	ShowTime   time.Time             `json:"show_time"`
	Capacity   int                   `json:"capacity"`
	Price      float64               `json:"price"`
	Status     entity.ScheduleStatus `json:"status"`
	CreatedAt  time.Time             `json:"created_at"`
	UpdatedAt  time.Time             `json:"updated_at"`
	Movie      MovieResponse         `json:"-"`
}

type ScheduleRequest struct {
	MovieID    uuid.UUID `json:"movie_id" validate:"required"`
	StudioName string    `json:"studio_name" validate:"required"`
	ShowTime   time.Time `json:"show_time" validate:"required"`
	Capacity   int       `json:"capacity" validate:"required,min=1"`
	Price      float64   `json:"price" validate:"required,gt=0"`
}

type ScheduleReportResponse struct {
	ScheduleID    uuid.UUID `json:"schedule_id"`
	MovieTitle    string    `json:"movie_title"`
	StudioName    string    `json:"studio_name"`
	ShowTime      time.Time `json:"show_time"`
	TicketSold    int       `json:"tickets_sold"`
	TotalRevenue  float64   `json:"total_revenue"`
	Capacity      int       `json:"capacity"`
	OccupancyRate string    `json:"occupancy_rate"`
}

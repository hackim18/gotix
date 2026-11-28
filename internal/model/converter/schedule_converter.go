package converter

import (
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
)

func SchedulesToScheduleResponses(schedules []entity.Schedule) []model.ScheduleResponse {
	responses := make([]model.ScheduleResponse, len(schedules))
	for i, schedule := range schedules {
		responses[i] = model.ScheduleResponse{
			ID:         schedule.ID,
			MovieID:    schedule.MovieID,
			StudioName: schedule.StudioName,
			ShowTime:   schedule.ShowTime,
			Capacity:   schedule.Capacity,
			Price:      schedule.Price,
			Status:     schedule.Status,
			CreatedAt:  schedule.CreatedAt,
			UpdatedAt:  schedule.UpdatedAt,
			Movie:      *MovieToMovieResponse(&schedule.Movie),
		}
	}
	return responses
}

func ScheduleToScheduleResponse(schedule *entity.Schedule) *model.ScheduleResponse {
	if schedule == nil {
		return nil
	}
	return &model.ScheduleResponse{
		ID:         schedule.ID,
		MovieID:    schedule.MovieID,
		StudioName: schedule.StudioName,
		ShowTime:   schedule.ShowTime,
		Capacity:   schedule.Capacity,
		Price:      schedule.Price,
		Status:     schedule.Status,
		CreatedAt:  schedule.CreatedAt,
		UpdatedAt:  schedule.UpdatedAt,
		Movie:      *MovieToMovieResponse(&schedule.Movie),
	}
}

func CreateScheduleToScheduleResponse(schedule *entity.Schedule) *model.ScheduleResponse {
	if schedule == nil {
		return nil
	}
	return &model.ScheduleResponse{
		ID:         schedule.ID,
		MovieID:    schedule.MovieID,
		StudioName: schedule.StudioName,
		ShowTime:   schedule.ShowTime,
		Capacity:   schedule.Capacity,
		Price:      schedule.Price,
		Status:     schedule.Status,
		CreatedAt:  schedule.CreatedAt,
		UpdatedAt:  schedule.UpdatedAt,
	}
}

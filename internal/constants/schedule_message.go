package constants

const (
	SchedulesFetched      = "Schedules fetched successfully"
	ScheduleFetched       = "Schedule fetched successfully"
	ScheduleCreated       = "Schedule created successfully"
	ScheduleUpdated       = "Schedule updated successfully"
	ScheduleDeleted       = "Schedule deleted successfully"
	ScheduleReportSuccess = "Schedule report fetched successfully"
)

const (
	ErrGetSchedules      = "Failed to get schedules"
	ErrNoSchedulesFound  = "No schedules found"
	ErrInvalidID         = "Invalid schedule ID"
	ErrGetScheduleByID   = "Failed to get schedule by ID"
	ErrScheduleNotFound  = "Schedule not found"
	ErrCreateSchedule    = "Failed to create schedule"
	ErrDeleteSchedule    = "Failed to delete schedule"
	ErrUpdateSchedule    = "Failed to update schedule"
	ErrScheduleConflict  = "Schedule already exists for the given show time and studio name"
	ErrGetScheduleReport = "Failed to get schedule report"
)

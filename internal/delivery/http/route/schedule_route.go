package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterScheduleRoutes(rg *gin.RouterGroup) {
	schedule := rg.Group("/v1/schedules")

	schedule.GET("/", c.ScheduleController.GetSchedules)
	schedule.GET("/:id", c.ScheduleController.GetScheduleByID)
	schedule.POST("/", c.AuthMiddleware, c.AdminMiddleware, c.ScheduleController.CreateSchedule)
	schedule.PUT("/:id", c.AuthMiddleware, c.AdminMiddleware, c.ScheduleController.UpdateSchedule)
	schedule.DELETE("/:id", c.AuthMiddleware, c.AdminMiddleware, c.ScheduleController.DeleteSchedule)
}

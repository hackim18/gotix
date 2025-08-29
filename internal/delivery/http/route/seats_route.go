package route

import (
	"github.com/gin-gonic/gin"
)

func (c *RouteConfig) RegisterSeatsRoutes(rg *gin.RouterGroup) {
	seat := rg.Group("/v1")

	seat.GET("/schedules/:id/seats", c.SeatController.GetSeatsByScheduleID)
	seat.POST("/schedules/:id/seats", c.AuthMiddleware, c.AdminMiddleware, c.SeatController.GenerateSeats)
	seat.DELETE("/schedules/:id/seats", c.AuthMiddleware, c.AdminMiddleware, c.SeatController.DeleteSeatsByScheduleID)
	seat.DELETE("/seats/:id", c.AuthMiddleware, c.AdminMiddleware, c.SeatController.DeleteSeatByID)
}

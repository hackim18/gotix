package route

import (
	"github.com/gin-gonic/gin"
)

func (c *RouteConfig) RegisterSeatsRoutes(rg *gin.RouterGroup) {
	seat := rg.Group("/v1")

	seat.GET("/schedules/:id/seats", c.SeatController.GetSeatsByScheduleID)
}

package route

import (
	"github.com/gin-gonic/gin"
)

func (c *RouteConfig) RegisterTicketsRoutes(rg *gin.RouterGroup) {
	ticket := rg.Group("/v1/tickets")

	ticket.GET("/", c.AuthMiddleware, c.TicketController.GetAll)
	ticket.GET("/:id", c.AuthMiddleware, c.TicketController.GetByID)
	ticket.POST("/", c.AuthMiddleware, c.TicketController.Create)
	ticket.PATCH("/:id/cancel", c.AuthMiddleware, c.TicketController.CancelTicket)
}

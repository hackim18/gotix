package route

import (
	"github.com/gin-gonic/gin"
)

func (c *RouteConfig) RegisterPaymentsRoutes(rg *gin.RouterGroup) {
	payment := rg.Group("/v1")

	payment.POST("/tickets/:id/pay", c.AuthMiddleware, c.PaymentController.PayTicket)
	payment.GET("/payments/:id", c.AuthMiddleware, c.PaymentController.GetPaymentByID)
}

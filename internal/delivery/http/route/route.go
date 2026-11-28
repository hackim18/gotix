package route

import (
	"github.com/hackim18/gotix/internal/delivery/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type RouteConfig struct {
	App                *gin.Engine
	Viper              *viper.Viper
	AuthMiddleware     gin.HandlerFunc
	AdminMiddleware    gin.HandlerFunc
	UserController     *http.UserController
	MovieController    *http.MovieController
	TicketController   *http.TicketController
	ScheduleController *http.ScheduleController
	SeatController     *http.SeatController
	PaymentController  *http.PaymentController
	ReportController   *http.ReportController
	SwaggerController  *http.SwaggerController
}

func (c *RouteConfig) Setup() {
	api := c.App.Group("/api")

	c.RegisterUserRoutes(api)
	c.RegisterMoviesRoutes(api)
	c.RegisterScheduleRoutes(api)
	c.RegisterSeatsRoutes(api)
	c.RegisterTicketsRoutes(api)
	c.RegisterPaymentsRoutes(api)
	c.RegisterReportRoutes(api)
	c.RegisterSwaggerRoutes(c.App)
	c.RegisterCommonRoutes(c.App)
}

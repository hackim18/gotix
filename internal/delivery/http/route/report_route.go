package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterReportRoutes(rg *gin.RouterGroup) {
	report := rg.Group("/v1/reports")

	report.GET("/summary", c.AuthMiddleware, c.AdminMiddleware, c.ReportController.GetSummaryReport)
	report.GET("/movie/:id", c.AuthMiddleware, c.AdminMiddleware, c.ReportController.GetMovieReport)
	report.GET("/schedule/:id", c.AuthMiddleware, c.AdminMiddleware, c.ReportController.GetScheduleReport)
}

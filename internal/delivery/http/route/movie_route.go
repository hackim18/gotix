package route

import (
	"github.com/gin-gonic/gin"
)

func (c *RouteConfig) RegisterMoviesRoutes(rg *gin.RouterGroup) {
	movie := rg.Group("/v1/movies")

	movie.GET("/", c.AuthMiddleware, c.MovieController.GetAll)
	movie.GET("/:id", c.AuthMiddleware, c.MovieController.GetByID)
	movie.POST("/", c.AuthMiddleware, c.AdminMiddleware, c.MovieController.Create)
	movie.PUT("/:id", c.AuthMiddleware, c.AdminMiddleware, c.MovieController.Update)
	movie.DELETE("/:id", c.AuthMiddleware, c.AdminMiddleware, c.MovieController.Delete)
}

package route

import (
	"gotix/internal/delivery/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type RouteConfig struct {
	App               *gin.Engine
	Viper             *viper.Viper
	AuthMiddleware    gin.HandlerFunc
	UserController    *http.UserController
	SwaggerController *http.SwaggerController
}

func (c *RouteConfig) Setup() {
	api := c.App.Group("/api/v1")

	c.RegisterUserRoutes(api)
	c.RegisterSwaggerRoutes(c.App)
	c.RegisterCommonRoutes(c.App)
}

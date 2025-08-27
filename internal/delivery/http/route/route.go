package route

import (
	"gotix/internal/delivery/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type RouteConfig struct {
	App               *gin.Engine
	AuthMiddleware    gin.HandlerFunc
	SwaggerController *http.SwaggerController
	Viper             *viper.Viper
}

func (c *RouteConfig) Setup() {
	// api := c.App.Group("/api/v1")

	c.RegisterSwaggerRoutes(c.App)
	c.RegisterCommonRoutes(c.App)
}

package config

import (
	"gotix/internal/delivery/http/middleware"
	"gotix/internal/delivery/http/route"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *gin.Engine
	Log      *logrus.Logger
	Validate *validator.Validate
	Viper    *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	authMiddleware := middleware.NewAuth(config.Viper)

	routeConfig := route.RouteConfig{
		App:            config.App,
		AuthMiddleware: authMiddleware,
		Viper:          config.Viper,
	}
	routeConfig.Setup()
}

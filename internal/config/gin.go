package config

import (
	"github.com/hackim18/gotix/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewGin(viper *viper.Viper, logger *logrus.Logger) *gin.Engine {
	if viper.GetString("WEB_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	app := gin.Default()

	app.Use(
		gin.Recovery(),
		SetupCORS(viper),
		middleware.RequestIDMiddleware(),
		middleware.LoggingMiddleware(logger),
		middleware.NewRateLimiter(viper),
	)

	return app
}

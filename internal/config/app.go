package config

import (
	"gotix/internal/delivery/http"
	"gotix/internal/delivery/http/middleware"
	"gotix/internal/delivery/http/route"
	"gotix/internal/repository"
	"gotix/internal/usecase"
	"gotix/internal/utils"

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
	JWT      *utils.JWTHelper
}

func Bootstrap(config *BootstrapConfig) {
	userRepository := repository.NewUserRepository(config.Log)

	userUseCase := usecase.NewUserUsecase(config.DB, config.Log, config.JWT, config.Validate, userRepository)

	userController := http.NewUserController(userUseCase, config.Log, config.Validate)

	authMiddleware := middleware.NewAuth(config.Viper)

	routeConfig := route.RouteConfig{
		App:            config.App,
		AuthMiddleware: authMiddleware,
		Viper:          config.Viper,
		UserController: userController,
	}
	routeConfig.Setup()
}

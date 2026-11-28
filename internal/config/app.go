package config

import (
	"github.com/hackim18/gotix/internal/delivery/http"
	"github.com/hackim18/gotix/internal/delivery/http/middleware"
	"github.com/hackim18/gotix/internal/delivery/http/route"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"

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
	movieRepository := repository.NewMovieRepository(config.Log)
	scheduleRepository := repository.NewScheduleRepository(config.Log)
	seatRepository := repository.NewSeatRepository(config.Log)
	ticketRepository := repository.NewTicketRepository(config.Log)
	paymentRepository := repository.NewPaymentRepository(config.Log)

	userUseCase := usecase.NewUserUsecase(config.DB, config.Log, config.JWT, config.Validate, userRepository)
	movieUseCase := usecase.NewMovieUsecase(config.DB, config.Log, config.Validate, movieRepository)
	scheduleUseCase := usecase.NewScheduleUsecase(config.DB, config.Log, config.Validate, movieUseCase, scheduleRepository)
	seatUseCase := usecase.NewSeatUsecase(config.DB, config.Log, config.Validate, seatRepository, scheduleRepository)
	ticketUseCase := usecase.NewTicketUsecase(config.DB, config.Log, config.Validate, ticketRepository, seatRepository, paymentRepository)
	paymentUseCase := usecase.NewPaymentUsecase(config.DB, config.Viper, config.Log, config.Validate, paymentRepository, ticketRepository)

	userController := http.NewUserController(userUseCase, config.Log, config.Validate)
	movieController := http.NewMovieController(movieUseCase, config.Log, config.Validate)
	scheduleController := http.NewScheduleController(scheduleUseCase, config.Log, config.Validate)
	seatController := http.NewSeatController(seatUseCase, config.Log, config.Validate)
	ticketController := http.NewTicketController(ticketUseCase, config.Log, config.Validate)
	paymentController := http.NewPaymentController(paymentUseCase, config.Log, config.Validate)
	reportController := http.NewReportController(config.Log, config.Validate, paymentUseCase, movieUseCase, scheduleUseCase)

	authMiddleware := middleware.NewAuth(userUseCase)
	adminMiddleware := middleware.NewAdminMiddleware()

	routeConfig := route.RouteConfig{
		App:                config.App,
		AuthMiddleware:     authMiddleware,
		AdminMiddleware:    adminMiddleware,
		Viper:              config.Viper,
		UserController:     userController,
		MovieController:    movieController,
		ScheduleController: scheduleController,
		TicketController:   ticketController,
		SeatController:     seatController,
		PaymentController:  paymentController,
		ReportController:   reportController,
	}
	routeConfig.Setup()
}

package main

import (
	"fmt"
	"github.com/hackim18/gotix/internal/command"
	"github.com/hackim18/gotix/internal/config"
	"github.com/hackim18/gotix/internal/utils"
)

func main() {
	viper := config.NewViper()
	log := config.NewLogger(viper)
	db := config.NewDatabase(viper, log)
	executor := command.NewCommandExecutor(viper, db)
	jwt := utils.NewJWT(viper)
	validate := config.NewValidator(viper)
	app := config.NewGin(viper, log)

	config.Bootstrap(&config.BootstrapConfig{
		Viper:    viper,
		Log:      log,
		DB:       db,
		JWT:      jwt,
		Validate: validate,
		App:      app,
	})

	if !executor.Execute(log) {
		return
	}

	webPort := viper.GetInt("PORT")
	err := app.Run(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

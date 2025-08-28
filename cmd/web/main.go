package main

import (
	"fmt"
	"gotix/internal/command"
	"gotix/internal/config"
)

func main() {
	viper := config.NewViper()
	log := config.NewLogger(viper)
	db := config.NewDatabase(viper, log)
	executor := command.NewCommandExecutor(viper, db)
	validate := config.NewValidator(viper)
	app := config.NewGin(viper, log)

	config.Bootstrap(&config.BootstrapConfig{
		Viper:    viper,
		Log:      log,
		DB:       db,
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

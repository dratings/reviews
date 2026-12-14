package main

import (
	"log"
	"reviews/config"
	"reviews/internal/app"
)

const configFile = ".env"

func main() {
	cfg, err := config.NewEnvConfig(configFile)
	if err != nil {
		log.Fatalf("ошибка при загрузке конфига: %v", err)
	}

	if err := app.RunApplication(cfg); err != nil {
		log.Fatalf("ошибка при запуске приложения: %v", err)
	}
}

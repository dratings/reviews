package app

import (
	"reviews/config"
	"reviews/internal/bootstrap"
)

func RunApplication(cfg config.Config) error {
	return bootstrap.RunHttpServer(cfg)
}

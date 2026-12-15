package app

import (
	"context"
	"net/http"

	"reviews/config"
	v1 "reviews/internal/api/rest/v1"
	"reviews/internal/bootstrap"
)

func RunApplication(cfg config.Config) error {
	c, err := NewContainer(context.Background(), cfg)
	if err != nil {
		return err
	}
	defer c.Close()

	mux := http.NewServeMux()
	v1.New(c.ReviewService(), c.ModerationService()).Register(mux)

	return bootstrap.RunHttpServer(cfg, mux)
}

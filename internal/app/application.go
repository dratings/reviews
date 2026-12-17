package app

import (
	"context"
	"log"

	"reviews/config"
	"reviews/internal/api/gateway"
	v1 "reviews/internal/api/grpc/v1"
	"reviews/internal/bootstrap"
)

func RunApplication(cfg config.Config) error {
	c, err := NewContainer(context.Background(), cfg)
	if err != nil {
		return err
	}
	defer c.Close()

	gatewayHandler, err := gateway.New(context.Background(), cfg.GrpcAddress())
	if err != nil {
		return err
	}

	go func() {
		if err := bootstrap.RunGatewayServer(cfg, gatewayHandler); err != nil {
			log.Printf("HTTP gateway остановлен: %v", err)
		}
	}()

	return bootstrap.RunGrpcServer(cfg, v1.New(c.ReviewService(), c.ModerationService()).Register)
}

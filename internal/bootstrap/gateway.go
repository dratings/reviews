package bootstrap

import (
	"log"
	"net/http"
	"reviews/config"
	"time"
)

func RunGatewayServer(cfg config.Config, handler http.Handler) error {
	srv := &http.Server{
		Addr:              cfg.HttpAddress(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HTTP gateway запущен на %s", cfg.HttpAddress())

	return srv.ListenAndServe()
}

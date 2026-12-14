package bootstrap

import (
	"log"
	"net/http"
	"reviews/config"
	"time"
)

func RunHttpServer(cfg config.Config) error {
	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:              cfg.HttpAddress(),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HTTP сервер запущен на %s", cfg.HttpAddress())

	return srv.ListenAndServe()
}

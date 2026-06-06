package main

import (
	"github.com/AlexeyChudov/dind-admission-controller/internal/http/proxy"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/AlexeyChudov/dind-admission-controller/internal/config"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	config := config.MustLoad()
	log := setupLogger(config.Env)
	server := http.Server{
		Addr:         config.Address,
		ReadTimeout:  config.Timeout * time.Second,
		WriteTimeout: config.Timeout * time.Second,
		IdleTimeout:  config.IdleTimeout * time.Second,
	}
	server.Handler = http.HandlerFunc(proxy.HandleHTTP(log))

	log.Info("server started at %s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Error("failed to start server")
	}
	log.Info("server stopped")

}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return log
}

package main

import (
	"github.com/AlexeyChudov/dind-admission-controller/internal/proxy"
	"log/slog"

	"net/http"
	"os"
	"time"

	"github.com/AlexeyChudov/dind-admission-controller/internal/config"
	"github.com/AlexeyChudov/dind-admission-controller/internal/middleware"
	"github.com/AlexeyChudov/dind-admission-controller/internal/policy"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()
	log := setupLogger(cfg.Env)
	policyEngine, err := policy.NewEngine(cfg.PolicyPath)
	if err != nil {
		log.Error("failed to load policy", "err", err)
		os.Exit(1)
	}

	proxy, err := proxy.CreateDockerProxy(cfg.DockerHost, cfg.Ca, cfg.Cert, cfg.Key)
	if err != nil {
		log.Error("Failed to create docker proxy", "err", err)
		os.Exit(1)
	}
	server := http.Server{
		Addr:         cfg.Address,
		ReadTimeout:  cfg.Timeout * time.Second,
		WriteTimeout: cfg.Timeout * time.Second,
		IdleTimeout:  cfg.IdleTimeout * time.Second,
	}
	server.Handler = middleware.PolicyMiddleware(log, policyEngine, proxy)
	log.Info("server started at", "address: ", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Error("failed to start server", "err", err)
		os.Exit(1)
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

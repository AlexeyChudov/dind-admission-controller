package main

import (
	"github.com/AlexeyChudov/dind-admission-controller/internal/handlers"
	"log/slog"
	"net/url"

	"net/http"
	"net/http/httputil"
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
	p, err := policy.LoadPolicy(cfg.PolicyPath)
	if err != nil {
		log.Error("failed to load policy", err)
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pReq *httputil.ProxyRequest) {
			dockerURL, err := url.Parse("http://127.0.0.1:2375")
			if err != nil {
				log.Error("failed to parse docker url")
			}
			pReq.SetURL(dockerURL)
		},
	}

	server := http.Server{
		Addr:         cfg.Address,
		ReadTimeout:  cfg.Timeout * time.Second,
		WriteTimeout: cfg.Timeout * time.Second,
		IdleTimeout:  cfg.IdleTimeout * time.Second,
	}
	server.Handler = handlers.Logger(log, middleware.PolicyMiddleware(p, proxy))
	log.Info("server started at", server.Addr)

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

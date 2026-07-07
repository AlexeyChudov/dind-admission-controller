package main

import (
	"context"
	"fmt"
	"github.com/AlexeyChudov/dind-admission-controller/internal/proxy/handlers"
	"github.com/AlexeyChudov/dind-admission-controller/internal/handlers"
	"log/slog"
	"net"
	"net/url"
	"strings"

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

	proxy, err := createDockerProxy(cfg.DockerHost)

	if err != nil {
		log.Error("Error creating docker proxy", err)
		os.Exit(1)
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

func createDockerProxy(dockerHost string) (*httputil.ReverseProxy, error) {
	var transport *http.Transport
	var targetURL *url.URL

	switch {
	case strings.HasPrefix(dockerHost, "unix://"):
		socketPath := strings.TrimPrefix(dockerHost, "unix://")
		targetURL = &url.URL{Scheme: "http", Host: "localhost"} // host не важен
		transport = &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
			},
		}
	case strings.HasPrefix(dockerHost, "tcp://"):
		// убираем префикс, оставляем host:port
		addr := strings.TrimPrefix(dockerHost, "tcp://")
		targetURL = &url.URL{Scheme: "http", Host: addr}
		transport = &http.Transport{}
	default:
		return nil, fmt.Errorf("unsupported docker-host scheme: %s", dockerHost)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.Transport = transport
	proxy.FlushInterval = 200 * time.Millisecond // для стримов
	fmt.Println("proxy", proxy)
	return proxy, nil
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

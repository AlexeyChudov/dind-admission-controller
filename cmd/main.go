package main

import (
	"context"
	"fmt"
	"github.com/AlexeyChudov/dind-admission-controller/internal/tls"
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
	policyEngine, err := policy.NewEngine(cfg.PolicyPath)
	if err != nil {
		log.Error("failed to load policy", err)
		os.Exit(1)
	}

	proxy, err := createDockerProxy(cfg.DockerHost, cfg.Ca, cfg.Cert, cfg.Key)
	if err != nil {
		log.Error("Failed to create docker proxy", err)
		os.Exit(1)
	}
	server := http.Server{
		Addr:         cfg.Address,
		ReadTimeout:  cfg.Timeout * time.Second,
		WriteTimeout: cfg.Timeout * time.Second,
		IdleTimeout:  cfg.IdleTimeout * time.Second,
	}
	server.Handler = middleware.PolicyMiddleware(log, policyEngine, proxy)
	log.Info("server started at", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Error("failed to start server", err)
		os.Exit(1)
	}
	log.Info("server stopped")

}

// createDockerProxy возвращает ReverseProxy, направляющий запросы на демон
func createDockerProxy(dockerHost, caCert, cert, key string) (*httputil.ReverseProxy, error) {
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
		// Если указаны сертификаты, считаем что демон слушает https (порт 2376 обычно)
		if caCert != "" {
			targetURL.Scheme = "https"
			tlsConfig, err := tls.MakeTLSConfig(caCert, cert, key)
			if err != nil {
				return nil, fmt.Errorf("TLS config: %w", err)
			}
			transport = &http.Transport{
				TLSClientConfig: tlsConfig,
			}
		}
	default:
		return nil, fmt.Errorf("unsupported docker-host scheme: %s", dockerHost)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.Transport = transport
	proxy.FlushInterval = 200 * time.Millisecond // для стримов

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

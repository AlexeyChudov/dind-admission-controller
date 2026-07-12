package proxy

import (
	"context"
	"fmt"
	"github.com/AlexeyChudov/dind-admission-controller/internal/tls"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// createDockerProxy возвращает ReverseProxy, направляющий запросы на демон
func CreateDockerProxy(dockerHost, caCert, cert, key string) (*httputil.ReverseProxy, error) {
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

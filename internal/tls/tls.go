package tls

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"github.com/AlexeyChudov/dind-admission-controller/internal/policy"
	"io"
	"net/http"
	"os"
	"strings"
)

// makeTLSConfig загружает сертификаты, которые сгенерировал dockerd (--tlsverify)
func MakeTLSConfig(caFile, certFile, keyFile string) (*tls.Config, error) {
	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to parse CA certificate")
	}

	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	return &tls.Config{
		RootCAs:      caPool,
		Certificates: []tls.Certificate{cert},
		// В продакшене лучше оставить MinVersion: tls.VersionTLS12
	}, nil
}

// policyMiddleware – обёртка, проверяющая запросы на создание контейнера
func policyMiddleware(p *policy.Policy, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Политики проверяем только для POST /containers/create
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create") {
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "", http.StatusBadRequest)
				return
			}

			r.Body.Close()
			reasons, err := p.CheckContainerCreate(bodyBytes)
			if err != nil {
				http.Error(w, "p check error: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if len(reasons) > 0 {
				resp := "Forbidden by p:\n" + strings.Join(reasons, "\n")
				http.Error(w, resp, http.StatusForbidden)
				return
			}

			// Восстанавливаем тело для передачи дальше
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			r.ContentLength = int64(len(bodyBytes))
		}

		next.ServeHTTP(w, r)
	})
}

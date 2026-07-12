package middleware

import (
	"bytes"
	"github.com/AlexeyChudov/dind-admission-controller/internal/policy"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

// policyMiddleware – обёртка, проверяющая запросы на создание контейнера
func PolicyMiddleware(log *slog.Logger, e *policy.Engine, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Политики проверяем только для POST /containers/create
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create") {
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "", http.StatusBadRequest)
				return
			}

			r.Body.Close()
			violations, err := e.Check(bodyBytes)
			if err != nil {
				http.Error(w, "policy check error: "+err.Error(), http.StatusInternalServerError)
				return
			}

			if len(violations) > 0 {
				response := "Request denied by security policy:\n" + strings.Join(violations, "\n")
				http.Error(w, response, http.StatusForbidden)
				log.Info("RESPONSE: ", response)
				return
			}

			// Восстанавливаем тело для передачи дальше
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			r.ContentLength = int64(len(bodyBytes))
		}

		next.ServeHTTP(w, r)
	})
}

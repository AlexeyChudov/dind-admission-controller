package middleware

import (
	"bytes"
	"github.com/AlexeyChudov/dind-admission-controller/internal/policy"
	"io"
	"net/http"
	"strings"
)

// policyMiddleware – обёртка, проверяющая запросы на создание контейнера
func PolicyMiddleware(p *policy.Policy, next http.Handler) http.Handler {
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

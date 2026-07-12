package handlers

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
)

// middleware для логирования поступающих запросов
func Logger(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyPresenceFlag := false
		if r.Body != nil {
			bodyPresenceFlag = true
		}
		dump, err := httputil.DumpRequest(r, bodyPresenceFlag)
		r.Body.Close()
		if err != nil {
			log.Error("failed to dump request", err)
		}
		log.Info("request dump", string(dump))
		next.ServeHTTP(w, r)
	})
}

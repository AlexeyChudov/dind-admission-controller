package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
)

var hopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Te", // canonicalized version of "TE"
	"Trailers",
	"Transfer-Encoding",
	"Upgrade",
}

func delHopHeaders(header http.Header) {
	for _, h := range hopHeaders {
		header.Del(h)
	}
}

func appendHostToXForwardHeader(header http.Header, host string) {
	// If we aren't the first proxy retain prior
	// X-Forwarded-For information as a comma+space
	// separated list and fold multiple headers into one.
	if prior, ok := header["X-Forwarded-For"]; ok {
		host = strings.Join(prior, ", ") + ", " + host
	}
	header.Set("X-Forwarded-For", host)
}

func HandleHTTP(log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client := &http.Client{
			Transport: http.DefaultTransport,
		}
		if client != nil {
			defer client.CloseIdleConnections()
		}
		//Сырой путь  и параметры url,
		//всегда нужно сбрасывать это поле при проксировании запроса, иначе http.Client вернет ошибку
		r.RequestURI = ""

		delHopHeaders(r.Header)
		//Для цепочки прокси,
		//ip сервера добавляется справа от ip хоста, который отапрвил сюда
		if clientIP, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			appendHostToXForwardHeader(r.Header, clientIP)
		} else {
			log.Error("Failed to get client IP address:", err)
		}
		log.Info("Request HEADERS: ", r.Header)

		resp, err := client.Do(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Error("Failed to send request:", err)
			return
		}

		defer resp.Body.Close()
		delHopHeaders(resp.Header)

		w.WriteHeader(resp.StatusCode)
		copyHeader(w.Header(), resp.Header)
		bytesCopied, err := io.Copy(w, resp.Body)
		if err != nil {
			http.Error(w, "failed to process request", http.StatusInternalServerError)
			log.Error("Failed to copy response body")
		}
		if bytesCopied != resp.ContentLength {
			http.Error(w, "failed to process request", http.StatusInternalServerError)
			log.Error(fmt.Sprintf("Copied %d bytes of %d", bytesCopied, r.ContentLength))
		}

		log.Info("Request processed successfully")
	}
}

func copyHeader(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

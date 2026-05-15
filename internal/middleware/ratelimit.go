package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/rodrigocavalhero/rate-limiter/internal/limiter"
)

const apiKeyHeader = "API_KEY"

// RateLimit wraps an HTTP handler with rate limiting.
func RateLimit(svc *limiter.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			token := strings.TrimSpace(r.Header.Get(apiKeyHeader))

			result, err := svc.Check(r.Context(), ip, token)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}

			if !result.Allowed {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(limiter.BlockedMessage))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

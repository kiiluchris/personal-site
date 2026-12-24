// Package platform holds the plumbing: middleware, CORS, logging, client IPs.
package platform

import (
	"net"
	"net/http"
	"strings"
	"time"
)

// RateLimit rejects clients that allow refuses, with 429 and a Retry-After header.
// The decision itself lives in internal/ratelimit.
func RateLimit(allow func(key string, now time.Time) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allow(ClientIP(r), time.Now()) {
			w.Header().Set("Retry-After", "10")
			http.Error(w, `{"error":"rate_limited"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ClientIP prefers Fly's header, which Fly's proxy sets and clients can't spoof through it.
func ClientIP(r *http.Request) string {
	if ip := r.Header.Get("Fly-Client-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return strings.TrimSpace(host)
}

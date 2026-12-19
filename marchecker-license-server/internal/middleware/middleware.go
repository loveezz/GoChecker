package middleware

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter implements a sliding-window in-memory rate limiter to block key brute forcing.
type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string][]time.Time
}

// NewRateLimiter creates a rate limiter allowing limit requests per window per key.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string][]time.Time),
	}
}

// Allow returns true when key has remaining quota in the current window.
func (rl *RateLimiter) Allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	hits := rl.buckets[key]
	kept := hits[:0]
	for _, ts := range hits {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= rl.limit {
		rl.buckets[key] = kept
		return false
	}
	rl.buckets[key] = append(kept, now)

	// Opportunistic cleanup to bound memory under distributed traffic.
	if len(rl.buckets) > 10000 {
		for k, v := range rl.buckets {
			if len(v) == 0 || v[len(v)-1].Before(cutoff) {
				delete(rl.buckets, k)
			}
		}
	}
	return true
}

// ClientIP extracts caller IP safely (only trusting X-Forwarded-For when configured).
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[0]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// SecurityHeaders adds strict HTTP defense headers for API and admin panel responses.
func SecurityHeaders(isAdmin bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Cache-Control", "no-store")
			if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
				w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			}
			if isAdmin {
				w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// EnforceHTTPS rejects plaintext HTTP outside localhost when requireHTTPS is enabled.
func EnforceHTTPS(requireHTTPS bool, trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if requireHTTPS && r.URL.Path != "/healthz" {
				isTLS := r.TLS != nil
				if !isTLS && trustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
					isTLS = true
				}
				ip := ClientIP(r, trustProxy)
				isLocal := ip == "127.0.0.1" || ip == "::1" || strings.HasPrefix(r.Host, "localhost")
				if !isTLS && !isLocal {
					WriteJSON(w, http.StatusUpgradeRequired, map[string]any{
						"ok":      false,
						"message": "HTTPS is required for all License Server requests.",
					})
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// LimitIP wraps an HTTP handler with per-IP rate limiting.
func LimitIP(rl *RateLimiter, trustProxy bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := ClientIP(r, trustProxy)
		if !rl.Allow("ip:" + ip) {
			WriteJSON(w, http.StatusTooManyRequests, map[string]any{
				"ok":      false,
				"message": "Too many requests. Please wait before trying again.",
			})
			return
		}
		next(w, r)
	}
}

// WriteJSON serializes v cleanly as JSON.
func WriteJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

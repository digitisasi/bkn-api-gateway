// Package server wires HTTP routing for the gateway.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/digitisasi/bkn-api-gateway/internal/config"
	"github.com/digitisasi/bkn-api-gateway/internal/gateway"
)

// New builds the fully configured HTTP handler.
func New(cfg config.Config) (http.Handler, error) {
	proxy, err := gateway.NewHandler(cfg.SIASNURL, cfg.Timeout, cfg.VerifySSL)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	// Health check — GET /
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"name":   cfg.Name,
			"status": "running",
		})
	})

	// Liveness/readiness probes for container platforms.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Catch-all proxy — ANY /api/{path...}, protected by the API key.
	protected := gateway.APIKey(cfg.APIKey)(proxy)
	mux.Handle("/api/", protected)
	mux.Handle("/api", protected)

	return withRecovery(withRequestLog(withLowerCasePath(mux))), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).String(),
		)
	})
}

func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				writeJSON(w, http.StatusInternalServerError, map[string]string{
					"error":   "Gateway Error",
					"message": "internal server error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// withLowerCasePath mirrors PHP/Lumen's case-insensitive routing for the
// fixed endpoints. Proxied paths are forwarded byte-for-byte.
func withLowerCasePath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case p == "/Healthz" || p == "/HEALTHZ":
			r.URL.Path = "/healthz"
		}
		next.ServeHTTP(w, r)
	})
}

// Package gateway implements the BKN Web Service API proxy.
package gateway

import (
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// Headers that must not be forwarded to the upstream BKN API.
// Kept identical to the original Lumen ProxyController for parity.
var hopHeaders = map[string]bool{
	"host":              true,
	"x-api-key":         true,
	"content-length":    true,
	"connection":        true,
	"accept-encoding":   true,
	"postman-token":     true,
	"user-agent":        true,
	"x-forwarded-for":   true,
	"x-real-ip":         true,
	"x-forwarded-host":  true,
	"x-forwarded-port":  true,
	"x-forwarded-proto": true,
	"forwarded":         true,
}

type Handler struct {
	upstream *url.URL
	timeout  time.Duration
	proxy    *httputil.ReverseProxy
}

// NewHandler builds a proxy handler pointed at the given base URL.
func NewHandler(baseURL string, timeout time.Duration, verifySSL bool) (*Handler, error) {
	target, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	if target.Scheme == "" || target.Host == "" {
		return nil, errors.New("upstream URL must include scheme and host")
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	h := &Handler{upstream: target, timeout: timeout}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout
	transport.TLSClientConfig = &tls.Config{
		// #nosec G402 -- verify flag is an explicit operator choice.
		InsecureSkipVerify: !verifySSL,
	}

	rp := &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: -1, // stream promptly (multipart uploads/downloads)
		ErrorHandler:  h.errorHandler,
	}
	rp.Rewrite = h.rewrite
	h.proxy = rp
	return h, nil
}

// ServeHTTP proxies the request to the configured upstream.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.proxy.ServeHTTP(w, r)
}

// rewrite builds the upstream request. The path after /api/ is forwarded as-is
// because the route only matches /api/* and SetURL appends the inbound path.
func (h *Handler) rewrite(pr *httputil.ProxyRequest) {
	// Pr.Rewrite runs with the inbound path still including /api; strip it
	// so the upstream receives the real BKN path.
	pr.In.URL.Path = strings.TrimPrefix(pr.In.URL.Path, "/api")
	if pr.In.URL.Path == "" {
		pr.In.URL.Path = "/"
	}
	pr.SetURL(&url.URL{Scheme: h.upstream.Scheme, Host: h.upstream.Host})
	pr.Out.URL.Path = pr.In.URL.Path
	pr.Out.URL.RawPath = ""
	pr.Out.URL.RawQuery = pr.In.URL.RawQuery
	pr.Out.Host = h.upstream.Host

	// Forward the original headers minus the excluded set.
	pr.Out.Header = make(http.Header, len(pr.In.Header))
	for key, values := range pr.In.Header {
		if hopHeaders[strings.ToLower(key)] {
			continue
		}
		pr.Out.Header[key] = append([]string(nil), values...)
	}

	// Pass the real client IP onward for upstream audit logs.
	if ip := clientIP(pr.In); ip != "" {
		pr.Out.Header.Set("X-Forwarded-For", ip)
	}

	pr.SetXForwarded()
}

// clientIP extracts the best-effort client IP from the request.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	if xr := r.Header.Get("X-Real-IP"); xr != "" {
		return strings.TrimSpace(xr)
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// errorHandler returns a 502 in the same shape as the Lumen implementation.
func (h *Handler) errorHandler(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = io.WriteString(w, `{"error":"Gateway Error","message":`+jsonString(err.Error())+`}`)
}

// jsonString escapes a Go string for safe embedding in JSON without importing encoding/json.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				const hex = "0123456789abcdef"
				b.WriteByte(hex[(r>>4)&0xF])
				b.WriteByte(hex[r&0xF])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// APIKey returns middleware enforcing the X-Api-Key header.
// An empty configured key disables authentication, matching the PHP gateway.
func APIKey(configured string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if configured == "" {
				next.ServeHTTP(w, r)
				return
			}
			provided := r.Header.Get("X-Api-Key")
			if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(configured)) != 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"Unauthorized","message":"Invalid or missing API key. Provide via X-Api-Key header."}`)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

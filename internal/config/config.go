// Package config loads runtime configuration from environment variables.
//
// The variable names intentionally match the original Lumen implementation
// so an existing .env file keeps working after migrating to Go.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Default values used when an environment variable is not set.
const (
	DefaultName     = "BKN Web Service API Gateway"
	DefaultSIASNURL = "https://apimws.bkn.go.id:8243"
	DefaultTimeout  = 60 * time.Second
)

// Config holds everything the gateway needs to run.
type Config struct {
	// Name is the application name shown by the health endpoint.
	Name string
	// APIKey protects the /api/* routes via the X-Api-Key header.
	// An empty API key disables authentication (parity with the PHP gateway).
	APIKey string
	// SIASNURL is the base URL of the BKN Web Service API.
	SIASNURL string
	// Timeout bounds how long a single upstream request may take.
	Timeout time.Duration
	// VerifySSL enables TLS certificate verification for upstream requests.
	VerifySSL bool
	// Addr is the listen address (e.g. ":8000").
	Addr string
}

// Load builds a Config from the process environment.
func Load() Config {
	return Config{
		Name:      envString("APP_NAME", DefaultName),
		APIKey:    envString("GATEWAY_API_KEY", ""),
		SIASNURL:  strings.TrimRight(envString("SIASN_WS_URL", DefaultSIASNURL), "/"),
		Timeout:   time.Duration(envInt("SIASN_TIMEOUT", int(DefaultTimeout/time.Second))) * time.Second,
		VerifySSL: envBool("SIASN_VERIFY_SSL", true),
		Addr:      envString("PORT", "8000"),
	}
}

// ListenAddr normalises the listen address, accepting either "8000" or ":8000".
func (c Config) ListenAddr() string {
	if strings.HasPrefix(c.Addr, ":") || strings.Contains(c.Addr, ".") {
		return c.Addr
	}
	return ":" + c.Addr
}

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

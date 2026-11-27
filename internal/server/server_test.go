package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/digitisasi/bkn-api-gateway/internal/config"
)

func TestHealthEndpoint(t *testing.T) {
	h, err := New(config.Config{
		Name:      "Test Gateway",
		SIASNURL:  "http://127.0.0.1:1",
		Timeout:   1000000000,
		VerifySSL: true,
		Addr:      "8000",
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "Test Gateway" || body["status"] != "running" {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestHealthz(t *testing.T) {
	h, _ := New(config.Config{SIASNURL: "http://127.0.0.1:1", Timeout: 1000000000, VerifySSL: true})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

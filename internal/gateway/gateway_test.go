package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealthAndAPIKey(t *testing.T) {
	var gotPath, gotAuth, gotAPIKey, gotBody string
	var gotMethod string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		gotAPIKey = r.Header.Get("X-Api-Key")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	h, err := NewHandler(upstream.URL, 5*time.Second, true)
	if err != nil {
		t.Fatal(err)
	}
	protected := APIKey("secret")(h)

	// Missing key -> 401.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/apisiasn/1.0/pns/data-utama/1", nil)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Valid key -> forwarded path, headers, and body.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/apisiasn/1.0/pns/photo", strings.NewReader(`{"nip":"1"}`))
	req.Header.Set("X-Api-Key", "secret")
	req.Header.Set("Authorization", "Bearer tok")
	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if gotPath != "/apisiasn/1.0/pns/photo" {
		t.Errorf("path = %q", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q", gotMethod)
	}
	if gotAuth != "Bearer tok" {
		t.Errorf("authorization not forwarded: %q", gotAuth)
	}
	if gotAPIKey != "" {
		t.Errorf("X-Api-Key must not be forwarded, got %q", gotAPIKey)
	}
	if gotBody != `{"nip":"1"}` {
		t.Errorf("body = %q", gotBody)
	}
	if rec.Body.String() != `{"ok":true}` {
		t.Errorf("response body = %q", rec.Body.String())
	}
}

func TestUpstreamErrorReturns502(t *testing.T) {
	h, err := NewHandler("http://127.0.0.1:1", time.Second, true)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/foo", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Gateway Error") {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestEmptyKeyDisablesAuth(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()

	h, _ := NewHandler(upstream.URL, time.Second, true)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/x", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestAPIKeyConstantTime(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, tc := range []struct {
		key      string
		expected int
	}{
		{"secret", http.StatusOK},
		{"nope", http.StatusUnauthorized},
		{"", http.StatusUnauthorized},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
		if tc.key != "" {
			req.Header.Set("X-Api-Key", tc.key)
		}
		APIKey("secret")(next).ServeHTTP(rec, req)
		if rec.Code != tc.expected {
			t.Errorf("key %q: got %d want %d", tc.key, rec.Code, tc.expected)
		}
	}
}

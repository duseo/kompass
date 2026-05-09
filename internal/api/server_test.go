package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/uutingram/kompass/internal/catalog"
)

// TestHealthEndpoint verifies Kompass's own liveness endpoint. It does not
// touch storage, so it runs without a Spanner emulator.
func TestHealthEndpoint(t *testing.T) {
	srv := NewServer(catalog.New(nil, nil, nil, nil), nil)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "UP" {
		t.Fatalf("status = %q, want UP", body["status"])
	}
}

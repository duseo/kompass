package registry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDiscoverParsesDescriptor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/kompass" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{
			"name":"orders",
			"version":"1.0.0",
			"owner":"checkout",
			"health":"/health",
			"dependencies":["inventory","payments"]
		}`))
	}))
	defer srv.Close()

	reg := New(time.Second, nil)
	services := reg.Discover(context.Background(), []string{srv.URL})

	if len(services) != 1 {
		t.Fatalf("discovered %d services, want 1", len(services))
	}
	s := services[0]
	if s.ID != "orders" || s.Name != "orders" {
		t.Errorf("id/name = %q/%q, want orders", s.ID, s.Name)
	}
	if s.Owner != "checkout" || s.Version != "1.0.0" {
		t.Errorf("owner/version = %q/%q", s.Owner, s.Version)
	}
	if s.Endpoint != srv.URL {
		t.Errorf("endpoint = %q, want %q", s.Endpoint, srv.URL)
	}
	if len(s.Dependencies) != 2 {
		t.Errorf("dependencies = %v, want 2", s.Dependencies)
	}
}

func TestDiscoverSkipsUnreachableAndInvalid(t *testing.T) {
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"good"}`))
	}))
	defer good.Close()
	// Returns 200 but an empty descriptor (missing name) => skipped.
	invalid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer invalid.Close()

	reg := New(time.Second, nil)
	services := reg.Discover(context.Background(), []string{
		good.URL,
		invalid.URL,
		"http://127.0.0.1:1", // unreachable
	})

	if len(services) != 1 {
		t.Fatalf("discovered %d services, want 1 (only the good one)", len(services))
	}
	if services[0].ID != "good" {
		t.Errorf("discovered %q, want good", services[0].ID)
	}
}

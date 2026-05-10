// Command mock-service is a tiny stand-in for a real microservice. It exposes
// the two endpoints Kompass expects — GET /.well-known/kompass and GET /health
// — configured entirely through environment variables, so a whole demo topology
// can be spun up from docker compose without writing any code.
//
// Environment variables:
//
//	SERVICE_NAME     service name         (default "mock")
//	SERVICE_OWNER    owning team          (default "platform")
//	SERVICE_VERSION  version string       (default "1.0.0")
//	SERVICE_DEPS     comma-separated deps  (default "")
//	HEALTHY          "false" to report DOWN (default healthy)
//	ADDR             listen address       (default ":8080")
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	name := env("SERVICE_NAME", "mock")
	owner := env("SERVICE_OWNER", "platform")
	version := env("SERVICE_VERSION", "1.0.0")
	addr := env("ADDR", ":8080")
	healthy := env("HEALTHY", "true") != "false"

	var deps []string
	if raw := os.Getenv("SERVICE_DEPS"); raw != "" {
		for _, d := range strings.Split(raw, ",") {
			if d = strings.TrimSpace(d); d != "" {
				deps = append(deps, d)
			}
		}
	}

	descriptor := map[string]any{
		"name":         name,
		"version":      version,
		"owner":        owner,
		"health":       "/health",
		"dependencies": deps,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/kompass", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, descriptor)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if healthy {
			writeJSON(w, http.StatusOK, map[string]string{"status": "UP"})
			return
		}
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "DOWN"})
	})

	log.Printf("mock-service %q listening on %s (deps=%v healthy=%v)", name, addr, deps, healthy)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

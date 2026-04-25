// Package registry discovers services from configuration. Each configured
// endpoint is expected to expose a Kompass descriptor at
// GET /.well-known/kompass; the registry fetches these descriptors and turns
// them into catalog entries.
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/uutingram/kompass/internal/model"
)

// wellKnownPath is the conventional discovery endpoint every service exposes.
const wellKnownPath = "/.well-known/kompass"

// Registry performs service discovery over HTTP.
type Registry struct {
	client *http.Client
	log    *slog.Logger
}

// New returns a Registry with the given timeout for discovery requests.
func New(timeout time.Duration, log *slog.Logger) *Registry {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if log == nil {
		log = slog.Default()
	}
	return &Registry{
		client: &http.Client{Timeout: timeout},
		log:    log,
	}
}

// Discover fetches the descriptor for every endpoint and returns the resulting
// catalog entries. Endpoints that cannot be reached or that return an invalid
// descriptor are logged and skipped rather than failing the whole batch, so a
// single unavailable service does not block discovery of the rest.
func (r *Registry) Discover(ctx context.Context, endpoints []string) []model.Service {
	var services []model.Service
	for _, endpoint := range endpoints {
		svc, err := r.discoverOne(ctx, endpoint)
		if err != nil {
			r.log.Warn("service discovery failed", "endpoint", endpoint, "error", err)
			continue
		}
		services = append(services, svc)
	}
	return services
}

// DiscoverOne fetches and parses the descriptor for a single endpoint.
func (r *Registry) discoverOne(ctx context.Context, endpoint string) (model.Service, error) {
	url := joinURL(endpoint, wellKnownPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return model.Service{}, fmt.Errorf("build request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return model.Service{}, fmt.Errorf("fetch descriptor: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.Service{}, fmt.Errorf("descriptor returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return model.Service{}, fmt.Errorf("read descriptor: %w", err)
	}

	var d model.Descriptor
	if err := json.Unmarshal(body, &d); err != nil {
		return model.Service{}, fmt.Errorf("parse descriptor: %w", err)
	}
	if d.Name == "" {
		return model.Service{}, fmt.Errorf("descriptor missing name")
	}

	return model.Service{
		ID:           d.Name,
		Name:         d.Name,
		Owner:        d.Owner,
		Version:      d.Version,
		Endpoint:     endpoint,
		Health:       d.Health,
		Dependencies: d.Dependencies,
	}, nil
}

// joinURL joins a base URL and a path with exactly one slash between them.
func joinURL(base, path string) string {
	if base != "" && base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}
	return base + path
}

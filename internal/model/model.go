// Package model defines the core domain types shared across Kompass.
//
// These types are deliberately small and free of persistence or transport
// concerns so they can be reused by the registry, storage, health and API
// layers without creating import cycles.
package model

import "time"

// Status represents the health state of a service.
type Status string

const (
	// StatusUp indicates the service responded successfully to a health check.
	StatusUp Status = "UP"
	// StatusDown indicates the service failed its most recent health check.
	StatusDown Status = "DOWN"
	// StatusUnknown indicates the service has not yet been checked.
	StatusUnknown Status = "UNKNOWN"
)

// Descriptor is the payload a monitored service exposes at
// GET /.well-known/kompass. It is the source of truth Kompass uses to
// discover a service's identity and dependencies.
type Descriptor struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Owner        string   `json:"owner"`
	Health       string   `json:"health"`
	Dependencies []string `json:"dependencies"`
}

// Service is a catalog entry describing a monitored API service.
type Service struct {
	// ID is the stable catalog identifier. Kompass uses the service name.
	ID string `json:"id"`
	// Name is the human-readable service name from its descriptor.
	Name string `json:"name"`
	// Owner is the team responsible for the service.
	Owner string `json:"owner"`
	// Version is the running service version.
	Version string `json:"version"`
	// Endpoint is the base URL Kompass polls (e.g. http://orders:8080).
	Endpoint string `json:"endpoint"`
	// Health is the path of the service's health endpoint (e.g. /health).
	Health string `json:"health"`
	// Dependencies lists the names of services this service depends on.
	Dependencies []string `json:"dependencies"`
}

// HealthURL returns the fully-qualified URL of the service's health endpoint.
func (s Service) HealthURL() string {
	path := s.Health
	if path == "" {
		path = "/health"
	}
	return joinURL(s.Endpoint, path)
}

// HealthCheck is the result of polling a service's health endpoint.
type HealthCheck struct {
	ServiceID string    `json:"service_id"`
	Status    Status    `json:"status"`
	LatencyMS int64     `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
}

// ServiceView combines a service with its most recent health check. It is the
// shape returned by the REST API and rendered on the dashboard.
type ServiceView struct {
	Service
	Status    Status    `json:"status"`
	LatencyMS int64     `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at,omitempty"`
}

// joinURL joins a base URL and a path with exactly one slash between them.
func joinURL(base, path string) string {
	if base == "" {
		return path
	}
	if base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}
	if path == "" {
		return base
	}
	if path[0] != '/' {
		return base + "/" + path
	}
	return base + path
}

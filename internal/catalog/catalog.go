// Package catalog is the application core. It ties together service discovery,
// Spanner persistence and the in-memory dependency graph, and exposes the
// read models consumed by the REST API, dashboard and health poller.
package catalog

import (
	"context"
	"log/slog"
	"sync"

	"github.com/uutingram/kompass/internal/graph"
	"github.com/uutingram/kompass/internal/model"
	"github.com/uutingram/kompass/internal/registry"
	"github.com/uutingram/kompass/internal/storage"
)

// Catalog owns the current view of the service world.
type Catalog struct {
	store     *storage.Store
	registry  *registry.Registry
	endpoints []string
	log       *slog.Logger

	mu       sync.RWMutex
	services []model.Service
	graph    *graph.Graph
}

// New constructs a Catalog. It starts empty; call Refresh to populate it.
func New(store *storage.Store, reg *registry.Registry, endpoints []string, log *slog.Logger) *Catalog {
	if log == nil {
		log = slog.Default()
	}
	return &Catalog{
		store:     store,
		registry:  reg,
		endpoints: endpoints,
		log:       log,
		graph:     graph.New(nil, nil),
	}
}

// Refresh re-discovers services from their descriptors, persists them and
// rebuilds the in-memory dependency graph. It is safe to call periodically.
func (c *Catalog) Refresh(ctx context.Context) error {
	services := c.registry.Discover(ctx, c.endpoints)
	if err := c.store.SaveServices(ctx, services); err != nil {
		return err
	}

	g := buildGraph(services)

	c.mu.Lock()
	c.services = services
	c.graph = g
	c.mu.Unlock()

	c.log.Info("catalog refreshed", "services", len(services), "edges", len(g.Edges()))
	return nil
}

// Services returns a snapshot of the currently discovered services. The poller
// uses this so it always checks the latest catalog.
func (c *Catalog) Services() []model.Service {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]model.Service, len(c.services))
	copy(out, c.services)
	return out
}

// Graph returns the current dependency graph.
func (c *Catalog) Graph() *graph.Graph {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.graph
}

// RecordHealth persists a health check result.
func (c *Catalog) RecordHealth(ctx context.Context, hc model.HealthCheck) error {
	return c.store.RecordHealth(ctx, hc)
}

// Views returns every service joined with its latest health check.
func (c *Catalog) Views(ctx context.Context) ([]model.ServiceView, error) {
	return c.store.Services(ctx)
}

// View returns a single service view, or (nil, nil) if it is unknown.
func (c *Catalog) View(ctx context.Context, id string) (*model.ServiceView, error) {
	return c.store.Service(ctx, id)
}

// ImpactedBy returns the services that would be affected if id became
// unhealthy, using the current dependency graph.
func (c *Catalog) ImpactedBy(id string) []string {
	return c.Graph().ImpactedBy(id)
}

// buildGraph derives graph nodes and edges from discovered services.
func buildGraph(services []model.Service) *graph.Graph {
	nodes := make([]string, 0, len(services))
	var edges []graph.Edge
	for _, s := range services {
		nodes = append(nodes, s.Name)
		for _, dep := range s.Dependencies {
			edges = append(edges, graph.Edge{Parent: s.Name, Child: dep})
		}
	}
	return graph.New(nodes, edges)
}

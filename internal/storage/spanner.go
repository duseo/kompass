// Package storage persists the Kompass catalog in Cloud Spanner. It works
// against the Cloud Spanner Emulator (set SPANNER_EMULATOR_HOST) exactly as it
// would against production Spanner, so the same code path is exercised locally
// and in the cloud.
package storage

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"
	"github.com/uutingram/kompass/internal/model"
)

// Store is a thin, cohesive wrapper around a Spanner client scoped to the
// Kompass catalog database.
type Store struct {
	client *spanner.Client
}

// Open creates a Store connected to the given database (for example
// "projects/p/instances/i/databases/d"). When SPANNER_EMULATOR_HOST is set the
// underlying client automatically targets the emulator.
func Open(ctx context.Context, database string) (*Store, error) {
	client, err := spanner.NewClient(ctx, database)
	if err != nil {
		return nil, fmt.Errorf("open spanner client: %w", err)
	}
	return &Store{client: client}, nil
}

// Close releases the underlying Spanner client.
func (s *Store) Close() {
	s.client.Close()
}

// SaveServices upserts services and replaces their dependency edges in a single
// read-write transaction, so the catalog is never observed in a half-updated
// state. UpdatedAt is written with the server-assigned commit timestamp.
func (s *Store) SaveServices(ctx context.Context, services []model.Service) error {
	_, err := s.client.ReadWriteTransaction(ctx, func(ctx context.Context, txn *spanner.ReadWriteTransaction) error {
		var mutations []*spanner.Mutation
		for _, svc := range services {
			mutations = append(mutations, spanner.InsertOrUpdate("Services",
				[]string{"ServiceID", "Name", "Owner", "Version", "Endpoint", "Health", "UpdatedAt"},
				[]any{svc.ID, svc.Name, svc.Owner, svc.Version, svc.Endpoint, svc.Health, spanner.CommitTimestamp},
			))

			// Replace the parent's dependency edges: delete the existing prefix,
			// then insert the current set.
			mutations = append(mutations, spanner.Delete("Dependencies", spanner.KeyRange{
				Start: spanner.Key{svc.ID},
				End:   spanner.Key{svc.ID},
				Kind:  spanner.ClosedClosed,
			}))
			for _, child := range svc.Dependencies {
				mutations = append(mutations, spanner.InsertOrUpdate("Dependencies",
					[]string{"ParentService", "ChildService"},
					[]any{svc.ID, child},
				))
			}
		}
		return txn.BufferWrite(mutations)
	})
	if err != nil {
		return fmt.Errorf("save services: %w", err)
	}
	return nil
}

// RecordHealth appends a health check result. CheckedAt uses the commit
// timestamp so ordering reflects the authoritative server commit order.
func (s *Store) RecordHealth(ctx context.Context, hc model.HealthCheck) error {
	_, err := s.client.Apply(ctx, []*spanner.Mutation{
		spanner.Insert("HealthChecks",
			[]string{"ServiceID", "CheckedAt", "Status", "LatencyMS"},
			[]any{hc.ServiceID, spanner.CommitTimestamp, string(hc.Status), hc.LatencyMS},
		),
	})
	if err != nil {
		return fmt.Errorf("record health for %q: %w", hc.ServiceID, err)
	}
	return nil
}

// Services returns every catalog entry joined with its most recent health
// check and populated with its dependency edges.
func (s *Store) Services(ctx context.Context) ([]model.ServiceView, error) {
	views, order, err := s.readServices(ctx, spanner.Statement{SQL: latestHealthSQL + " ORDER BY s.Name"})
	if err != nil {
		return nil, err
	}
	if err := s.attachDependencies(ctx, views); err != nil {
		return nil, err
	}
	out := make([]model.ServiceView, 0, len(order))
	for _, id := range order {
		out = append(out, *views[id])
	}
	return out, nil
}

// Service returns a single catalog entry by ID, or (nil, nil) if not found.
func (s *Store) Service(ctx context.Context, id string) (*model.ServiceView, error) {
	stmt := spanner.Statement{
		SQL:    latestHealthSQL + " WHERE s.ServiceID = @id",
		Params: map[string]any{"id": id},
	}
	views, _, err := s.readServices(ctx, stmt)
	if err != nil {
		return nil, err
	}
	view, ok := views[id]
	if !ok {
		return nil, nil
	}
	if err := s.attachDependencies(ctx, views); err != nil {
		return nil, err
	}
	return view, nil
}

// latestHealthSQL selects services with their most recent health check.
// The correlated subquery picks the newest CheckedAt per service; a LEFT JOIN
// keeps services that have never been checked yet (NULL health columns).
const latestHealthSQL = `
SELECT s.ServiceID, s.Name, s.Owner, s.Version, s.Endpoint, s.Health,
       h.Status, h.LatencyMS, h.CheckedAt
FROM Services AS s
LEFT JOIN HealthChecks AS h
  ON h.ServiceID = s.ServiceID
  AND h.CheckedAt = (
    SELECT MAX(h2.CheckedAt) FROM HealthChecks AS h2 WHERE h2.ServiceID = s.ServiceID
  )`

// readServices runs a query producing the standard service+health columns and
// returns the rows keyed by ID together with the encounter order.
func (s *Store) readServices(ctx context.Context, stmt spanner.Statement) (map[string]*model.ServiceView, []string, error) {
	iter := s.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	views := make(map[string]*model.ServiceView)
	var order []string
	err := iterate(iter, func(row *spanner.Row) error {
		var (
			id, name                     string
			owner, version, endpoint     spanner.NullString
			health, status              spanner.NullString
			latency                     spanner.NullInt64
			checkedAt                   spanner.NullTime
		)
		if err := row.Columns(&id, &name, &owner, &version, &endpoint, &health, &status, &latency, &checkedAt); err != nil {
			return err
		}
		view := &model.ServiceView{
			Service: model.Service{
				ID:       id,
				Name:     name,
				Owner:    owner.StringVal,
				Version:  version.StringVal,
				Endpoint: endpoint.StringVal,
				Health:   health.StringVal,
			},
			Status:    model.StatusUnknown,
			LatencyMS: latency.Int64,
		}
		if status.Valid {
			view.Status = model.Status(status.StringVal)
		}
		if checkedAt.Valid {
			view.CheckedAt = checkedAt.Time
		}
		views[id] = view
		order = append(order, id)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("query services: %w", err)
	}
	return views, order, nil
}

// attachDependencies loads the Dependencies table and fills in the child list
// for each known service view.
func (s *Store) attachDependencies(ctx context.Context, views map[string]*model.ServiceView) error {
	iter := s.client.Single().Query(ctx, spanner.Statement{
		SQL: "SELECT ParentService, ChildService FROM Dependencies ORDER BY ParentService, ChildService",
	})
	defer iter.Stop()

	err := iterate(iter, func(row *spanner.Row) error {
		var parent, child string
		if err := row.Columns(&parent, &child); err != nil {
			return err
		}
		if v, ok := views[parent]; ok {
			v.Dependencies = append(v.Dependencies, child)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("query dependencies: %w", err)
	}
	return nil
}

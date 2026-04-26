package storage

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/uutingram/kompass/internal/model"
)

func TestSchemaDDLDemonstratesSpannerFeatures(t *testing.T) {
	ddl := strings.Join(SchemaDDL(), "\n")
	for _, want := range []string{
		"allow_commit_timestamp=true", // commit timestamps
		"INTERLEAVE IN PARENT Services", // interleaved child table
		"CREATE INDEX ServicesByOwner",  // secondary index
		"CREATE INDEX DependenciesByChild",
	} {
		if !strings.Contains(ddl, want) {
			t.Errorf("schema DDL missing %q", want)
		}
	}
}

func TestSchemaDDLReturnsCopy(t *testing.T) {
	a := SchemaDDL()
	a[0] = "mutated"
	if SchemaDDL()[0] == "mutated" {
		t.Fatal("SchemaDDL returned a shared slice; callers can mutate internal state")
	}
}

// TestStoreRoundTrip is an integration test that runs only when the Cloud
// Spanner Emulator is available (SPANNER_EMULATOR_HOST). It exercises the real
// read-write transaction, commit-timestamp and query code paths end to end.
func TestStoreRoundTrip(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set; skipping Spanner integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const (
		project  = "kompass-test"
		instance = "kompass"
		database = "catalog"
	)
	if err := Setup(ctx, project, instance, database); err != nil {
		t.Fatalf("setup: %v", err)
	}

	store, err := Open(ctx, "projects/"+project+"/instances/"+instance+"/databases/"+database)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	services := []model.Service{
		{ID: "orders", Name: "orders", Owner: "checkout", Version: "1.0.0",
			Endpoint: "http://orders:8080", Health: "/health",
			Dependencies: []string{"inventory", "payments"}},
		{ID: "inventory", Name: "inventory", Owner: "warehouse", Version: "2.1.0",
			Endpoint: "http://inventory:8080", Health: "/health"},
		{ID: "payments", Name: "payments", Owner: "finance", Version: "3.0.1",
			Endpoint: "http://payments:8080", Health: "/health"},
	}
	if err := store.SaveServices(ctx, services); err != nil {
		t.Fatalf("save services: %v", err)
	}

	if err := store.RecordHealth(ctx, model.HealthCheck{
		ServiceID: "orders", Status: model.StatusUp, LatencyMS: 12,
	}); err != nil {
		t.Fatalf("record health: %v", err)
	}

	views, err := store.Services(ctx)
	if err != nil {
		t.Fatalf("list services: %v", err)
	}
	if len(views) != 3 {
		t.Fatalf("got %d services, want 3", len(views))
	}

	orders, err := store.Service(ctx, "orders")
	if err != nil {
		t.Fatalf("get service: %v", err)
	}
	if orders == nil {
		t.Fatal("orders not found")
	}
	if orders.Status != model.StatusUp {
		t.Errorf("orders status = %q, want UP", orders.Status)
	}
	if orders.LatencyMS != 12 {
		t.Errorf("orders latency = %d, want 12", orders.LatencyMS)
	}
	if len(orders.Dependencies) != 2 {
		t.Errorf("orders dependencies = %v, want 2", orders.Dependencies)
	}

	// A service that was never health-checked reports UNKNOWN.
	inventory, err := store.Service(ctx, "inventory")
	if err != nil {
		t.Fatalf("get inventory: %v", err)
	}
	if inventory.Status != model.StatusUnknown {
		t.Errorf("inventory status = %q, want UNKNOWN", inventory.Status)
	}

	// Unknown service returns (nil, nil).
	missing, err := store.Service(ctx, "does-not-exist")
	if err != nil {
		t.Fatalf("get missing: %v", err)
	}
	if missing != nil {
		t.Errorf("missing service = %+v, want nil", missing)
	}
}

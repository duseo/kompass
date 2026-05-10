# Architecture

Kompass is a single Go binary composed of small, cohesive packages. Data flows
in one direction — from discovery, through the application core, into storage —
and is served back out through the REST API and dashboard.

## Components

```
                 ┌────────────┐   /.well-known/kompass    ┌───────────┐
   config.yaml ─▶│  registry  │◀──────────────────────────│  services │
                 └─────┬──────┘        /health poll ──────▶│           │
                       │                                   └───────────┘
                       ▼
   ┌────────────┐  ┌────────────┐      read/write txns     ┌───────────┐
   │   health   │─▶│  catalog   │◀────────────────────────▶│  Spanner  │
   │   poller   │  └─────┬──────┘                          └───────────┘
   └────────────┘        │ builds
                         ▼
                   ┌────────────┐        REST + HTML        ┌───────────┐
                   │   graph    │──────────────────────────▶│  api /    │
                   └────────────┘                           │ dashboard │
                                                            └───────────┘
```

### `internal/model`
The shared domain vocabulary: `Service`, `Descriptor`, `HealthCheck`,
`ServiceView`, `Status`. It has no dependencies on other Kompass packages, which
keeps the import graph acyclic.

### `internal/config`
Loads YAML configuration and applies environment-variable overrides for the
values that differ between environments (listen address, Spanner coordinates,
emulator host). A missing file falls back to defaults plus environment.

### `internal/registry`
Service discovery. For each configured endpoint it fetches
`GET /.well-known/kompass`, parses the descriptor, and produces a `Service`.
Unreachable or invalid endpoints are logged and skipped so one bad service does
not block discovery of the rest.

### `internal/storage`
The Cloud Spanner persistence layer. It exposes a small `Store` with
`SaveServices` (a read-write transaction that upserts services and replaces
their dependency edges atomically), `RecordHealth` (an append using a commit
timestamp), and read methods that join services with their latest health check.
`Setup` idempotently creates the instance, database and schema — used against
the emulator and by the `-init` command.

### `internal/health`
The poller. On a fixed interval it checks every service's health endpoint
concurrently, measuring latency and interpreting the response, then hands each
result to a record callback. It has no knowledge of storage — it is wired to
`catalog.RecordHealth` in `main`.

### `internal/graph`
An immutable dependency graph. An edge `parent -> child` means "parent depends
on child", so impact analysis (`ImpactedBy`) is a reverse breadth-first
traversal that is cycle-safe. This package is pure and fully unit-tested.

### `internal/catalog`
The application core. It owns the current set of services and the current graph
behind a read-write mutex, exposes a `Services()` snapshot for the poller, and
provides the read models (`Views`, `View`, `ImpactedBy`) consumed by the API.
`Refresh` re-runs discovery, persists the result and rebuilds the graph.

### `internal/api`
A thin `chi` HTTP layer. Handlers read from the catalog and render JSON or the
embedded HTML dashboard. Cross-cutting concerns (request ID, panic recovery,
structured request logging via `slog`) are middleware.

### `cmd/kompass`
Composition root. It loads config, optionally initializes the schema, opens the
store, wires discovery/catalog/poller/API together, runs the background loops,
and handles graceful shutdown on SIGINT/SIGTERM.

## Concurrency model

Three goroutines run alongside the HTTP server:

1. **Health poller** — ticks every `poll.interval`, checking all services
   concurrently.
2. **Refresh loop** — ticks on the same interval, re-discovering services so the
   catalog and graph stay current without a restart.
3. **HTTP server** — serves API and dashboard requests.

Shared state (`services`, `graph`) lives in `catalog` and is guarded by a
`sync.RWMutex`. Reads (API, poller snapshot) take the read lock; refresh takes
the write lock briefly to swap in new state.

## Failure behaviour

- A service that cannot be discovered is skipped, not fatal.
- A failed health check is recorded as `DOWN`, not dropped.
- A `DOWN` service triggers downstream-impact computation over the graph.
- A storage error on record is logged; polling continues.

These choices keep Kompass useful precisely when the environment is unhealthy —
which is when a service catalog matters most.

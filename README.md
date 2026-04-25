# Kompass

**A lightweight service catalog and dependency discovery platform for API-based microservices.**

Modern organizations run many API services, and engineers routinely lose track of
what exists, who owns it, what depends on what, and whether it is healthy. Kompass
answers those questions with a small, self-contained tool: services advertise
themselves through a well-known endpoint, Kompass discovers them, polls their
health, stores the catalog in Cloud Spanner, and renders a dependency graph plus a
downstream-impact view when something breaks.

Kompass is intentionally small. It is built to demonstrate clean platform
engineering — architecture, storage, infrastructure and developer experience —
rather than feature count.

## How it works

Every monitored service exposes a descriptor:

```
GET /.well-known/kompass
{
  "name": "orders",
  "version": "1.0.0",
  "owner": "checkout",
  "health": "/health",
  "dependencies": ["inventory", "payments"]
}
```

Kompass reads the list of service endpoints from configuration, fetches each
descriptor to build the catalog, and polls every service's health endpoint on a
fixed interval (default 30s). Results are written to Cloud Spanner. An in-memory
dependency graph is rebuilt on each discovery pass, so when a service goes DOWN
Kompass can compute the downstream services impacted by graph traversal.

```
                 ┌────────────┐   /.well-known/kompass    ┌───────────┐
   config.yaml ─▶│  registry  │◀──────────────────────────│  services │
                 └─────┬──────┘        /health poll ──────▶│           │
                       │                                   └───────────┘
                       ▼
                 ┌────────────┐      read/write txns      ┌───────────┐
                 │  catalog   │◀─────────────────────────▶│  Spanner  │
                 └─────┬──────┘                           └───────────┘
                       │ builds
                       ▼
                 ┌────────────┐        REST + HTML         ┌───────────┐
                 │   graph    │───────────────────────────▶│ dashboard │
                 └────────────┘                            └───────────┘
```

## REST API

| Method & path       | Description                                             |
|---------------------|---------------------------------------------------------|
| `GET /services`     | All services with latest status, latency, dependencies  |
| `GET /services/{id}`| A single service plus the services it would impact      |
| `GET /graph`        | Dependency graph nodes, edges and current impact map    |
| `GET /health`       | Kompass's own liveness probe                            |
| `GET /`             | HTML dashboard                                           |

## Quickstart (local)

Kompass runs against the **Cloud Spanner Emulator**, so no Google Cloud account is
needed for local development.

```bash
# 1. Start the emulator (Docker)
docker run -d -p 9010:9010 -p 9020:9020 gcr.io/cloud-spanner-emulator/emulator

# 2. Point Kompass at it
export SPANNER_EMULATOR_HOST=localhost:9010

# 3. Create the instance/database/schema, then run
go run ./cmd/kompass -init      # idempotent schema setup
go run ./cmd/kompass             # start the server

# 4. Open the dashboard
open http://localhost:8080
```

> Full `docker compose up` orchestration (Kompass + emulator + init) and cloud
> deployment via Terraform/Kubernetes are tracked in the roadmap and added on top
> of this core application.

## Development

```bash
make build            # build ./bin/kompass
make test             # unit tests (no emulator needed)
make test-integration # includes Spanner emulator round-trip tests
make lint             # golangci-lint
make fmt              # gofmt + go vet
```

The storage integration test is skipped automatically unless
`SPANNER_EMULATOR_HOST` is set.

## Repository layout

```
cmd/kompass/        entrypoint (server + -init)
internal/
  config/           configuration loading
  model/            core domain types
  registry/         service discovery (/.well-known/kompass)
  storage/          Cloud Spanner persistence + schema
  health/           health poller
  graph/            dependency graph + impact analysis
  catalog/          application core wiring the above together
  api/              chi REST API + HTML dashboard
config.yaml         sample configuration
```

## Storage

Kompass uses the official Cloud Spanner Go client against the emulator via
`SPANNER_EMULATOR_HOST`. The schema is deliberately small but demonstrates
read-write transactions, server-assigned commit timestamps, an interleaved child
table and secondary indexes. See `internal/storage/schema.go`.

## License

MIT — see [LICENSE](LICENSE).

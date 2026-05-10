# Design

This document explains the *why* behind Kompass's design decisions. For the
*what*, see [architecture.md](architecture.md); for individual trade-offs, see
the [ADRs](adr/).

## Goals

- Answer four questions about a fleet of services: what exists, who owns it,
  what depends on what, and is it healthy.
- Feel like a real internal developer tool: clean architecture, real
  infrastructure, good docs and DX.
- Stay small. Feature count is explicitly *not* the objective.

## Non-goals

Authentication, Kubernetes operators, message queues, distributed tracing and
speculative abstractions are deliberately out of scope. Each would add surface
area without changing the core demonstration. They are noted in the
[roadmap](roadmap.md) instead.

## Key decisions

### Pull-based discovery via a well-known endpoint

Services advertise themselves at `GET /.well-known/kompass`. Kompass pulls this
descriptor rather than requiring services to push registrations. Pull keeps
services ignorant of Kompass (they only implement a documented convention),
makes the catalog self-healing (re-discovery corrects drift), and avoids a
registration API with its own auth and lifecycle. See
[ADR-0002](adr/0002-service-discovery.md).

### Cloud Spanner as the store

Spanner models the domain naturally: services, their interleaved health-check
history, and a dependency edge table with a secondary index for reverse lookups.
It also lets the project demonstrate transactions, commit timestamps and
interleaving against a free local emulator that behaves like production. See
[ADR-0001](adr/0001-storage.md).

### In-memory graph, persisted edges

Dependency edges are stored in Spanner but the traversable graph is rebuilt in
memory on each discovery pass. Impact queries are then pure, fast and trivially
testable, while the durable edge table remains the source of truth. See
[ADR-0003](adr/0003-dependency-graph.md).

### Function callbacks over interfaces

The poller depends on a `ServicesFunc` and a `RecordFunc` rather than a
`Storage` interface. For a codebase this size, two small function values express
the dependency more directly than an interface with one implementation, and they
keep tests trivial (pass a closure). Interfaces are introduced only where a real
seam exists.

### `slog` for structured logging

The standard library's `slog` gives structured, leveled logs with zero third
party dependencies, matching the "small but production-quality" bar.

## Consistency and correctness

- `SaveServices` runs in a single read-write transaction: services are upserted
  and their dependency edges replaced together, so the catalog is never read in
  a half-updated state.
- Health-check ordering uses the server-assigned commit timestamp, so "latest
  check" reflects true commit order rather than a client clock.
- Graph traversal tracks visited nodes, so dependency cycles cannot cause
  infinite loops.

## Testing strategy

- **Pure logic** (graph traversal, health interpretation, discovery parsing) is
  covered by fast unit tests with no external dependencies.
- **Storage** has both pure unit tests (schema/DDL invariants) and an
  emulator-gated integration test that exercises the real transaction, commit
  timestamp and query paths. It skips automatically when
  `SPANNER_EMULATOR_HOST` is unset, so `go test ./...` is always green locally
  and runs the full path in CI.

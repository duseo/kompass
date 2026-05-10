# ADR 0003 — Dependency graph: in-memory, edges persisted

- Status: Accepted
- Date: 2026-07-18

## Context

A core Kompass feature is answering "if service X becomes unhealthy, which
services are impacted?". This requires traversing dependency relationships. We
need to decide where the traversable graph lives and how impact is computed.

## Decision

Persist dependency **edges** in Spanner (the `Dependencies` table), but build the
**traversable graph in memory** on each discovery pass.

Edges are directed: `parent -> child` means "parent depends on child".
Therefore, if a child becomes unhealthy, every service that transitively depends
on it is impacted. Impact analysis (`graph.ImpactedBy`) is a **reverse
breadth-first traversal** over the edges, tracking visited nodes so cycles
terminate.

The graph type is immutable: `graph.New(nodes, edges)` returns a value that is
only read, and `catalog` swaps in a freshly built graph under a write lock when
discovery refreshes.

## Alternatives considered

- **Query Spanner per impact request** — recursive/graph queries on every API
  call add latency and complexity for a graph that is small and changes slowly.
- **A dedicated graph database** — massive overkill for hundreds of nodes and
  edges; adds an operational dependency for no real benefit at this scale.
- **Mutable shared graph** — updating a live graph in place invites data races;
  rebuild-and-swap is simpler to reason about and cheap here.

## Consequences

- Impact queries are pure, fast and fully unit-testable with no I/O.
- The durable edge table remains the source of truth; the in-memory graph is a
  derived, disposable projection rebuilt on refresh.
- Memory use is proportional to the number of services and edges — negligible
  for the target scale, and a natural fit given the catalog is already held in
  memory for the poller.
- Cycles in the dependency data are handled safely rather than assumed absent.

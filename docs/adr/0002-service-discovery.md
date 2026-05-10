# ADR 0002 — Service discovery: pull-based well-known endpoint

- Status: Accepted
- Date: 2026-07-18

## Context

Kompass must learn which services exist and what they depend on. Two broad
approaches: services **push** registrations to Kompass, or Kompass **pulls**
metadata from services. We also need a way for a service to describe its
identity, owner, version, health endpoint and dependencies.

## Decision

Adopt **pull-based discovery** using a **well-known endpoint**. Every monitored
service exposes:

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

Kompass reads a list of service base URLs from configuration, fetches each
descriptor, and builds the catalog. Discovery re-runs periodically so the
catalog self-heals as services change.

The `/.well-known/` prefix follows the IETF convention (RFC 8615) for
site-wide metadata, which makes the endpoint predictable and unlikely to collide
with application routes.

## Alternatives considered

- **Push registration API** — services POST their metadata to Kompass. This
  couples every service to Kompass's API and lifecycle (auth, retries, dedup)
  and lets the catalog drift when a service dies without deregistering.
- **Service-mesh / platform metadata** — richer but assumes a specific mesh and
  is far heavier than the project's scope.
- **Static catalog file** — simplest, but hand-maintained metadata rots quickly
  and cannot reflect live health.

## Consequences

- Services stay ignorant of Kompass: they implement one documented convention
  and nothing more.
- The catalog is self-correcting — re-discovery fixes drift, and a service that
  disappears simply stops being discovered.
- Discovery is best-effort: unreachable or invalid endpoints are logged and
  skipped so one bad service does not block the batch.
- Kompass needs network reachability to each service and a configured endpoint
  list (provided via config / ConfigMap).

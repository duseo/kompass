# Roadmap

Kompass is intentionally small. The items below are deliberately *out* of the
current scope; they are recorded so the boundaries are explicit and the natural
next steps are clear.

## Near term

- **Persisted health history views** — expose latency/uptime trends per service
  from the `HealthChecks` table (the data is already retained).
- **Change events** — emit a structured log/event when a service transitions
  UP↔DOWN, so alerts can hang off Kompass.
- **Config reload** — watch the config file / a ConfigMap and reload the service
  list without a restart.
- **Dashboard graph view** — render the dependency graph visually (e.g. with a
  small client-side library) in addition to the table.

## Medium term

- **Authentication & authorization** — protect the API and dashboard; currently
  out of scope by design.
- **Pluggable storage** — introduce a storage seam if a second backend is ever
  needed (today a single Spanner implementation makes an interface premature).
- **Push registration** — optionally allow services to self-register in addition
  to pull-based discovery, for environments where scraping is undesirable.
- **Retention / TTL** — age out old health checks (Spanner row TTL) to bound
  storage growth.

## Explicitly not planned

- Kubernetes operator / CRDs
- Message queues or event bus
- Distributed tracing
- A bespoke metrics pipeline (Kompass complements, not replaces, your
  observability stack)

## Housekeeping

- Add OpenAPI documentation for the REST API.
- Publish container images to a registry from CI.
- Expand integration tests to cover the refresh loop end to end.

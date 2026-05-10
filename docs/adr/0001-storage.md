# ADR 0001 — Storage: Cloud Spanner

- Status: Accepted
- Date: 2026-07-18

## Context

Kompass needs to persist a service catalog, a history of health checks, and the
dependency edges between services. The store should be something a platform team
would plausibly run, should model the data cleanly, and should be testable
locally without cloud credentials.

## Decision

Use **Google Cloud Spanner**, via the official Go client, with the **Cloud
Spanner Emulator** for local development and CI (selected through
`SPANNER_EMULATOR_HOST`).

The schema is small but exercises real Spanner features:

- **Commit timestamps** (`allow_commit_timestamp=true`) on `Services.UpdatedAt`
  and `HealthChecks.CheckedAt`, so ordering reflects server commit order.
- **Interleaving**: `HealthChecks` is interleaved in `Services` for locality —
  a service and its checks are stored together — with `ON DELETE CASCADE`.
- **Secondary indexes**: `ServicesByOwner` and `DependenciesByChild` (the latter
  supports reverse dependency lookups).
- **Read-write transactions**: `SaveServices` upserts a service and replaces its
  dependency edges atomically.

## Alternatives considered

- **PostgreSQL** — perfectly capable and simpler to run, but it would not
  demonstrate the Spanner-specific capabilities (interleaving, commit
  timestamps, the emulator workflow) that are a goal of this project.
- **In-memory / SQLite** — trivial to test, but not representative of a real
  platform backend and unable to show transactional/commit-timestamp semantics.

## Consequences

- The same code path runs against the emulator and production Spanner, so local
  development closely mirrors deployment.
- A production deployment requires provisioning Spanner (handled by the
  Terraform module) — heavier than a single Postgres container, which is an
  accepted trade-off given the demonstration goals.
- Schema lives in two places for production: `internal/storage/schema.go`
  (emulator/`-init`) and `terraform/main.tf` (production). These must be kept in
  sync; the ownership rule is documented in `docs/terraform.md`.

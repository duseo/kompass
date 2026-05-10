# Quickstart

Two ways to run Kompass locally: the full Docker Compose environment (Kompass +
Spanner emulator + example services) or a bare `go run` against the emulator.

## Option A — Docker Compose (recommended)

Brings up the Spanner emulator, initializes the schema, starts Kompass, and runs
three example services (`orders`, `inventory`, `payments`) that expose real
descriptors and health endpoints.

```bash
docker compose up --build
```

Then open <http://localhost:8080> for the dashboard, or hit the API:

```bash
curl -s localhost:8080/services | jq
curl -s localhost:8080/graph    | jq
```

`orders` depends on `inventory` and `payments`, so you can observe the
dependency graph and, by making a service unhealthy, the downstream-impact view.

Tear down with:

```bash
docker compose down
```

## Option B — go run against the emulator

```bash
# 1. Start the Cloud Spanner emulator
docker run -d -p 9010:9010 -p 9020:9020 \
  gcr.io/cloud-spanner-emulator/emulator

# 2. Tell Kompass to use it
export SPANNER_EMULATOR_HOST=localhost:9010

# 3. Create the instance/database/schema (idempotent), then run
go run ./cmd/kompass -init
go run ./cmd/kompass
```

Kompass reads `config.yaml` by default; point it elsewhere with
`-config path/to/config.yaml`. Because the example services from Option A are not
running here, the catalog will be empty until you add reachable endpoints to the
`services:` list.

## Running the tests

```bash
make test              # unit tests, no emulator needed
make test-integration  # includes the Spanner emulator round-trip test
```

`make test-integration` expects `SPANNER_EMULATOR_HOST` (defaults to
`localhost:9010`). Without it, the storage integration test skips itself.

## Configuration reference

| YAML key            | Env override            | Default        |
|---------------------|-------------------------|----------------|
| `server.addr`       | `KOMPASS_ADDR`          | `:8080`        |
| `poll.interval`     | —                       | `30s`          |
| `poll.timeout`      | —                       | `5s`           |
| `spanner.project`   | `SPANNER_PROJECT`       | `kompass-dev`  |
| `spanner.instance`  | `SPANNER_INSTANCE`      | `kompass`      |
| `spanner.database`  | `SPANNER_DATABASE`      | `catalog`      |
| `spanner.emulator_host` | `SPANNER_EMULATOR_HOST` | *(unset)*  |
| `services`          | —                       | *(empty)*      |

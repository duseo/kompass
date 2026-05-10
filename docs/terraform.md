# Deploying to Google Cloud with Terraform

The `terraform/` module provisions the Google Cloud resources Kompass needs to
run against production Cloud Spanner. It is complete and valid; it does not need
to be applied to review the project, but it can be.

## What it creates

| Resource | Purpose |
|----------|---------|
| `google_spanner_instance.kompass` | The Spanner instance (default 100 processing units). |
| `google_spanner_database.catalog` | The `catalog` database, created with the Kompass schema (mirrors `internal/storage/schema.go`). |
| `google_service_account.kompass` | A dedicated runtime identity for the app. |
| `google_spanner_database_iam_member.db_user` | Grants that identity `roles/spanner.databaseUser` on the database only (least privilege). |

## Prerequisites

- Terraform >= 1.5 and the `google` provider (`~> 6.0`).
- A GCP project with the Spanner API enabled.
- Credentials with rights to manage Spanner and IAM (e.g. `gcloud auth
  application-default login`).

## Usage

```bash
cd terraform
cp terraform.tfvars.example terraform.tfvars
# edit terraform.tfvars: set project_id and, for dev, deletion_protection=false

terraform init
terraform plan
terraform apply
```

Useful outputs:

```bash
terraform output database_id            # feed to the Spanner Go client
terraform output service_account_email  # bind via Workload Identity
```

## Wiring the app to the created resources

`database_id` has the form
`projects/<project>/instances/kompass/databases/catalog`. Kompass builds this
from `spanner.project` / `spanner.instance` / `spanner.database` in config (or
the `SPANNER_*` env vars), so set those to match your Terraform variables and
**do not** set `SPANNER_EMULATOR_HOST` in production — the client then targets
real Spanner and authenticates as the runtime service account.

On GKE, bind the Kubernetes ServiceAccount in `deployments/deployment.yaml` to
`service_account_email` via Workload Identity (see the commented annotation in
that manifest).

## Schema ownership

Against the emulator, Kompass creates the schema itself (`-init`). Against
production, **Terraform owns the schema** via the database `ddl`. If you change
`internal/storage/schema.go`, mirror the change in `terraform/main.tf` (adding
new statements as a schema update rather than editing existing ones).

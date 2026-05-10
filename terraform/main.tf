# Provisions everything Kompass needs to run against production Cloud Spanner:
# an instance, a database with the catalog schema, a dedicated runtime service
# account, and the minimal IAM required to read and write the database.

resource "google_spanner_instance" "kompass" {
  name             = var.instance_name
  config           = var.spanner_config
  display_name     = var.instance_display_name
  processing_units = var.processing_units

  labels = {
    app       = "kompass"
    managed_by = "terraform"
  }
}

resource "google_spanner_database" "catalog" {
  instance            = google_spanner_instance.kompass.name
  name                = var.database_name
  deletion_protection = var.deletion_protection

  # Schema mirrors internal/storage/schema.go. Keep the two in sync.
  ddl = [
    <<-EOT
    CREATE TABLE Services (
      ServiceID STRING(128) NOT NULL,
      Name      STRING(256) NOT NULL,
      Owner     STRING(256),
      Version   STRING(64),
      Endpoint  STRING(512),
      Health    STRING(256),
      UpdatedAt TIMESTAMP NOT NULL OPTIONS (allow_commit_timestamp=true),
    ) PRIMARY KEY (ServiceID)
    EOT
    ,
    "CREATE INDEX ServicesByOwner ON Services(Owner)",
    <<-EOT
    CREATE TABLE HealthChecks (
      ServiceID STRING(128) NOT NULL,
      CheckedAt TIMESTAMP NOT NULL OPTIONS (allow_commit_timestamp=true),
      Status    STRING(16) NOT NULL,
      LatencyMS INT64 NOT NULL,
    ) PRIMARY KEY (ServiceID, CheckedAt DESC),
      INTERLEAVE IN PARENT Services ON DELETE CASCADE
    EOT
    ,
    <<-EOT
    CREATE TABLE Dependencies (
      ParentService STRING(128) NOT NULL,
      ChildService  STRING(128) NOT NULL,
    ) PRIMARY KEY (ParentService, ChildService)
    EOT
    ,
    "CREATE INDEX DependenciesByChild ON Dependencies(ChildService)",
  ]
}

resource "google_service_account" "kompass" {
  account_id   = var.service_account_id
  display_name = "Kompass runtime"
  description  = "Runtime identity for the Kompass service catalog."
}

# Grant the runtime account read/write access to the database only (least
# privilege — not instance-wide admin).
resource "google_spanner_database_iam_member" "db_user" {
  instance = google_spanner_instance.kompass.name
  database = google_spanner_database.catalog.name
  role     = "roles/spanner.databaseUser"
  member   = "serviceAccount:${google_service_account.kompass.email}"
}

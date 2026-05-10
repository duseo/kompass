output "spanner_instance" {
  description = "Cloud Spanner instance name."
  value       = google_spanner_instance.kompass.name
}

output "spanner_database" {
  description = "Cloud Spanner database name."
  value       = google_spanner_database.catalog.name
}

output "database_id" {
  description = "Fully-qualified database path for the Spanner Go client."
  value       = "projects/${var.project_id}/instances/${google_spanner_instance.kompass.name}/databases/${google_spanner_database.catalog.name}"
}

output "service_account_email" {
  description = "Email of the Kompass runtime service account."
  value       = google_service_account.kompass.email
}

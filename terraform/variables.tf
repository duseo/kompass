variable "project_id" {
  description = "GCP project ID that will host the Spanner instance."
  type        = string
}

variable "region" {
  description = "Default region for regional resources."
  type        = string
  default     = "europe-west1"
}

variable "spanner_config" {
  description = "Spanner instance configuration (e.g. regional-europe-west1)."
  type        = string
  default     = "regional-europe-west1"
}

variable "instance_name" {
  description = "Cloud Spanner instance name."
  type        = string
  default     = "kompass"
}

variable "instance_display_name" {
  description = "Human-readable Spanner instance name."
  type        = string
  default     = "Kompass Catalog"
}

variable "processing_units" {
  description = "Spanner processing units (100 PU = 0.1 node). 100 is the smallest production unit."
  type        = number
  default     = 100
}

variable "database_name" {
  description = "Cloud Spanner database name."
  type        = string
  default     = "catalog"
}

variable "deletion_protection" {
  description = "Prevent accidental deletion of the Spanner database."
  type        = bool
  default     = true
}

variable "service_account_id" {
  description = "Account ID for the Kompass runtime service account."
  type        = string
  default     = "kompass-runtime"
}

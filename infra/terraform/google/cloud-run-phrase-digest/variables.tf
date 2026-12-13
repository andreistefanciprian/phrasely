variable "project_id" {
  description = "Google Cloud project that owns the Phrase Digest job."
  type        = string
}

variable "region" {
  description = "Google Cloud region for the Phrase Digest job and scheduler."
  type        = string
}

variable "environment" {
  description = "Environment label applied to Phrase Digest resources."
  type        = string
  default     = "production"
}

variable "job_name" {
  description = "Cloud Run Phrase Digest job name."
  type        = string
  default     = "phrase-digest"
}

variable "initial_image" {
  description = "Existing versioned Artifact Registry image used to create the job. GitHub Actions manages later image changes."
  type        = string

  validation {
    condition = (
      can(regex("(@sha256:[0-9a-f]{64}|:[^/:]+)$", var.initial_image)) &&
      !endswith(lower(var.initial_image), ":latest")
    )
    error_message = "initial_image must use an explicit non-latest tag or SHA-256 digest."
  }
}

variable "deployer_service_account_email" {
  description = "Shared GitHub Cloud Run deployer service account created by the cloud-run-deployment root."
  type        = string
}

variable "terraform_state_bucket" {
  description = "GCS bucket containing the private-networking Terraform state read by this root."
  type        = string
}

variable "private_networking_state_prefix" {
  description = "GCS prefix of the private-networking Terraform state."
  type        = string
  default     = "google/private-networking"
}

variable "database_url_secret_id" {
  description = "Existing Secret Manager secret ID containing DATABASE_URL."
  type        = string
  default     = "api-database-url"
}

variable "resend_api_key_secret_id" {
  description = "Existing Secret Manager secret ID containing RESEND_API_KEY."
  type        = string
  default     = "api-resend-api-key"
}

variable "base_url" {
  description = "Public frontend origin used for Phrase Digest links."
  type        = string

  validation {
    condition     = can(regex("^https://[^/]+$", var.base_url))
    error_message = "base_url must be an HTTPS origin without a trailing slash or path."
  }
}

variable "email_from" {
  description = "Sender address used by the Phrase Digest worker."
  type        = string
}

variable "log_level" {
  description = "Log level for the Phrase Digest worker."
  type        = string
  default     = "DEBUG"

  validation {
    condition     = contains(["DEBUG", "INFO", "WARN", "ERROR"], var.log_level)
    error_message = "log_level must be one of DEBUG, INFO, WARN, or ERROR."
  }
}

variable "task_timeout" {
  description = "Cloud Run task timeout. Keep this longer than the worker's internal five-minute timeout."
  type        = string
  default     = "600s"
}

variable "scheduler_name" {
  description = "Cloud Scheduler trigger name."
  type        = string
  default     = "phrase-digest"
}

variable "scheduler_schedule" {
  description = "Unix-cron schedule used by the Phrase Digest trigger."
  type        = string
}

variable "scheduler_time_zone" {
  description = "IANA timezone used to interpret the Phrase Digest schedule."
  type        = string
  default     = "Australia/Adelaide"
}

variable "scheduler_paused" {
  description = "Keep the Phrase Digest Scheduler paused. Set false only after a deliberate Cloud Run Job execution succeeds."
  type        = bool
  default     = true
}

variable "deletion_protection" {
  description = "Protect the Cloud Run job from accidental Terraform deletion."
  type        = bool
  default     = true
}

variable "project_id" {
  description = "Google Cloud project that owns the secrets."
  type        = string
}

variable "region" {
  description = "Google Cloud region used by the provider. Secret replication is automatic."
  type        = string
}

variable "environment" {
  description = "Environment label applied to managed secrets."
  type        = string
  default     = "production"
}

variable "api_secret_ids" {
  description = "Secret Manager container IDs used by the API. Values and versions are managed outside Terraform."
  type        = set(string)
  default = [
    "api-database-url",
    "api-cloud-sql-validation-database-url",
    "api-elevenlabs-api-key",
    "api-jwt-secret",
    "api-openai-api-key",
    "api-r2-access-key-id",
    "api-r2-secret-access-key",
    "api-resend-api-key",
    "api-reviewer-password-hash",
  ]

  validation {
    condition = alltrue([
      for id in var.api_secret_ids : can(regex("^api-[a-z0-9-]+$", id))
    ])
    error_message = "Every API secret ID must start with api- and contain only lowercase letters, digits, and hyphens."
  }
}

variable "connector_secret_ids" {
  description = "Secret Manager container IDs used by infrastructure connectors. Values and versions are managed by their owning roots."
  type        = set(string)
  default     = ["cloudflare-tunnel-token"]

  validation {
    condition = alltrue([
      for id in var.connector_secret_ids : can(regex("^[a-z0-9][a-z0-9-]+$", id))
    ])
    error_message = "Every connector secret ID must contain only lowercase letters, digits, and hyphens."
  }
}

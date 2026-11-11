variable "project_id" {
  description = "Google Cloud project containing the Cloud Run services."
  type        = string
}

variable "region" {
  description = "Google Cloud region containing the Artifact Registry repository."
  type        = string
}

variable "artifact_registry_repository_id" {
  description = "Existing Artifact Registry repository containing deployable images."
  type        = string
}

variable "github_repository_id" {
  description = "Immutable numeric GitHub repository ID allowed to impersonate the deployer service account."
  type        = string
}

variable "workload_identity_pool_id" {
  description = "Existing GitHub Actions Workload Identity Pool ID."
  type        = string
  default     = "github-actions"
}

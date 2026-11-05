variable "project_id" {
  description = "Google Cloud project that owns the registry and identity pool."
  type        = string
}

variable "region" {
  description = "Artifact Registry repository location."
  type        = string
}

variable "repository_id" {
  description = "Artifact Registry repository ID."
  type        = string
  default     = "phrasely"
}

variable "github_repository" {
  description = "GitHub repository in owner/name form; used for readable metadata only."
  type        = string
}

variable "github_repository_id" {
  description = "Immutable GitHub numeric repository ID allowed to authenticate."
  type        = string
}

variable "github_repository_owner_id" {
  description = "Immutable GitHub numeric repository-owner ID allowed to authenticate."
  type        = string
}

variable "github_ref" {
  description = "Only workflows running on this Git ref may authenticate."
  type        = string
  default     = "refs/heads/main"
}

variable "workload_identity_pool_id" {
  description = "Workload Identity Pool ID."
  type        = string
  default     = "github-actions"
}

variable "workload_identity_provider_id" {
  description = "GitHub OIDC provider ID within the pool."
  type        = string
  default     = "github"
}

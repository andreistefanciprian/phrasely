variable "project_id" {
  description = "Google Cloud project that owns the Cloud Run service."
  type        = string
}

variable "region" {
  description = "Google Cloud region for the Cloud Run service."
  type        = string
}

variable "environment" {
  description = "Environment label applied to the Cloud Run service."
  type        = string
  default     = "production"
}

variable "service_name" {
  description = "Cloud Run frontend service name."
  type        = string
  default     = "frontend"
}

variable "initial_image" {
  description = "Existing versioned Artifact Registry image used to create the service. GitHub Actions manages later image changes."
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
  description = "GCS bucket containing the API and private-networking Terraform states read by this root."
  type        = string
}

variable "api_state_prefix" {
  description = "GCS prefix of the cloud-run-api Terraform state."
  type        = string
  default     = "google/cloud-run-api"
}

variable "private_networking_state_prefix" {
  description = "GCS prefix of the private-networking Terraform state."
  type        = string
  default     = "google/private-networking"
}

variable "api_private_hostname" {
  description = "Private API hostname resolved through the VPC-only Cloud DNS zone."
  type        = string
  default     = "api.internal.getphrasely.com"

  validation {
    condition     = can(regex("^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$", var.api_private_hostname))
    error_message = "api_private_hostname must be a lowercase fully qualified hostname."
  }
}

variable "audio_public_base_url" {
  description = "Public origin for editorial landing-page audio."
  type        = string
  default     = "https://assets.getphrasely.com"
}

variable "max_instance_count" {
  description = "Maximum number of frontend instances."
  type        = number
  default     = 2

  validation {
    condition     = var.max_instance_count >= 1
    error_message = "max_instance_count must be at least 1."
  }
}

variable "deletion_protection" {
  description = "Protect the Cloud Run service from accidental Terraform deletion."
  type        = bool
  default     = true
}

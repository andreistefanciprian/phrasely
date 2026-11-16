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
  description = "Cloud Run MCP service name."
  type        = string
  default     = "mcp"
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
  description = "GCS bucket containing the API and networking Terraform states read by this root."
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
  description = "Private API hostname without a trailing dot."
  type        = string
  default     = "api.internal.getphrasely.com"
}

variable "mcp_base_url" {
  description = "Public HTTPS origin advertised by MCP OAuth discovery."
  type        = string
  default     = "https://mcp.getphrasely.com"

  validation {
    condition     = can(regex("^https://[^/]+$", var.mcp_base_url))
    error_message = "mcp_base_url must be an HTTPS origin without a trailing slash or path."
  }
}

variable "frontend_base_url" {
  description = "Public HTTPS frontend origin containing the OAuth consent page."
  type        = string
  default     = "https://getphrasely.com"

  validation {
    condition     = can(regex("^https://[^/]+$", var.frontend_base_url))
    error_message = "frontend_base_url must be an HTTPS origin without a trailing slash or path."
  }
}

variable "max_instance_count" {
  description = "Maximum number of MCP instances."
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

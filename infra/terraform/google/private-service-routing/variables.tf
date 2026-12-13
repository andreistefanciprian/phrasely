variable "project_id" {
  description = "Google Cloud project that owns the load balancer and Cloud Run API."
  type        = string
}

variable "region" {
  description = "Region shared by the internal load balancer, serverless NEG, and Cloud Run API."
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

variable "mcp_state_prefix" {
  description = "GCS prefix of the cloud-run-mcp Terraform state."
  type        = string
  default     = "google/cloud-run-mcp"
}

variable "frontend_state_prefix" {
  description = "GCS prefix of the cloud-run-frontend Terraform state."
  type        = string
  default     = "google/cloud-run-frontend"
}

variable "api_private_hostname" {
  description = "Private API hostname without a trailing dot."
  type        = string
}

variable "mcp_hostnames" {
  description = "Public MCP Host headers routed to the MCP backend service."
  type        = list(string)

  validation {
    condition     = length(var.mcp_hostnames) > 0
    error_message = "mcp_hostnames must contain at least one hostname."
  }
}

variable "frontend_hostnames" {
  description = "Public frontend Host headers routed to the frontend backend service."
  type        = list(string)

  validation {
    condition     = length(var.frontend_hostnames) > 0
    error_message = "frontend_hostnames must contain at least one hostname."
  }
}

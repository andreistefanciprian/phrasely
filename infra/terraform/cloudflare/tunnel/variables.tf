variable "cloudflare_account_id" {
  description = "Cloudflare account that owns the tunnel."
  type        = string
}

variable "cloudflare_api_token" {
  description = "Cloudflare API token used by Terraform."
  type        = string
  sensitive   = true
}

variable "terraform_state_bucket" {
  description = "GCS bucket containing the private-service-routing and Cloud SQL states."
  type        = string
}

variable "private_service_routing_state_prefix" {
  description = "GCS prefix of the private-service-routing Terraform state."
  type        = string
  default     = "google/private-service-routing"
}

variable "cloud_sql_state_prefix" {
  description = "GCS prefix of the Cloud SQL Terraform state."
  type        = string
  default     = "google/cloud-sql"
}

variable "tunnel_name" {
  description = "Name of the remotely managed Cloudflare Tunnel."
  type        = string
  default     = "phrasely-production"
}

variable "frontend_hostname" {
  description = "Public frontend hostname."
  type        = string
}

variable "mcp_hostname" {
  description = "Public MCP hostname."
  type        = string
}

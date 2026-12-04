variable "project_id" {
  description = "Google Cloud project that owns the connector."
  type        = string
}

variable "region" {
  description = "Region containing the application VPC and internal load balancer."
  type        = string
  default     = "australia-southeast1"
}

variable "zone" {
  description = "Zone for the initial single connector VM."
  type        = string
  default     = "australia-southeast1-a"
}

variable "terraform_state_bucket" {
  description = "GCS bucket containing upstream Terraform states."
  type        = string
}

variable "private_networking_state_prefix" {
  description = "GCS prefix of the private-networking Terraform state."
  type        = string
  default     = "google/private-networking"
}

variable "secrets_state_prefix" {
  description = "GCS prefix of the secrets Terraform state."
  type        = string
  default     = "google/secrets"
}

variable "tunnel_token_secret_id" {
  description = "Secret Manager container that receives the Cloudflare connector token."
  type        = string
  default     = "cloudflare-tunnel-token"
}

variable "cloudflare_tunnel_token" {
  description = "One-time connector token retrieved from Cloudflare. Ephemeral and written to Secret Manager through a write-only field."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "tunnel_token_version" {
  description = "Operator-controlled rotation generation for the write-only secret value. Increment when rotating the token."
  type        = string
  default     = "1"
}

variable "machine_type" {
  description = "Compute Engine machine type for the connector."
  type        = string
  default     = "e2-micro"
}

variable "cloudflared_version" {
  description = "Pinned cloudflared GitHub release."
  type        = string
  default     = "2026.11.0"
}

variable "cloudflared_deb_sha256" {
  description = "SHA-256 of the pinned cloudflared Linux amd64 Debian package."
  type        = string
  default     = "5305dbaf62984e92e7daa29cdd6a35a4797edc23385d4c5b8422ff97eb96a19b"

  validation {
    condition     = can(regex("^[0-9a-f]{64}$", var.cloudflared_deb_sha256))
    error_message = "cloudflared_deb_sha256 must be a lowercase SHA-256 digest."
  }
}

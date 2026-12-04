variable "cloudflare_account_id" {
  description = "Cloudflare account ID that owns the public R2 bucket."
  type        = string
  validation {
    condition     = length(trimspace(var.cloudflare_account_id)) > 0
    error_message = "cloudflare_account_id must not be empty."
  }
}

variable "cloudflare_api_token" {
  description = "Cloudflare API token used to manage R2 and zone cache rules."
  type        = string
  sensitive   = true
  validation {
    condition     = length(trimspace(var.cloudflare_api_token)) > 0
    error_message = "cloudflare_api_token must not be empty."
  }
}

variable "cloudflare_zone_id" {
  description = "Cloudflare zone ID for getphrasely.com."
  type        = string
  validation {
    condition     = length(trimspace(var.cloudflare_zone_id)) > 0
    error_message = "cloudflare_zone_id must not be empty."
  }
}

variable "public_r2_bucket_name" {
  description = "Name of the public R2 bucket used for editorial landing-page audio."
  type        = string
  default     = "phrasely-public-audio"
  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9-]*[a-z0-9]$", var.public_r2_bucket_name)) && length(var.public_r2_bucket_name) >= 3 && length(var.public_r2_bucket_name) <= 63
    error_message = "public_r2_bucket_name must be 3-63 characters of lowercase letters, numbers, or hyphens, and must start and end with a letter or number."
  }
}

variable "public_hostname" {
  description = "Public custom hostname through which landing-page audio is served."
  type        = string
  default     = "assets.getphrasely.com"
  validation {
    condition     = can(regex("^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$", var.public_hostname))
    error_message = "public_hostname must be a lowercase fully qualified hostname."
  }
}

variable "edge_ttl_seconds" {
  description = "Edge cache TTL for immutable public audio objects."
  type        = number
  default     = 31536000
  validation {
    condition     = var.edge_ttl_seconds >= 1 && floor(var.edge_ttl_seconds) == var.edge_ttl_seconds
    error_message = "edge_ttl_seconds must be a positive whole number."
  }
}

variable "mcp_hostname" {
  description = "MCP hostname that must never be cached."
  type        = string
  default     = "mcp.getphrasely.com"
}

variable "frontend_hostname" {
  description = "Frontend hostname containing the OAuth authorization endpoint."
  type        = string
  default     = "getphrasely.com"
}

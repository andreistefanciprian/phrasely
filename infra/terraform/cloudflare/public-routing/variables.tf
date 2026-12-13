variable "cloudflare_api_token" {
  description = "Cloudflare API token used by Terraform."
  type        = string
  sensitive   = true
}

variable "canonical_zone_id" {
  description = "Cloudflare zone ID for the canonical public application domain."
  type        = string
}

variable "legacy_zone_id" {
  description = "Cloudflare zone ID for the legacy application domain retained for redirects."
  type        = string
}

variable "tunnel_id" {
  description = "Cloudflare Tunnel UUID produced by the cloudflare/tunnel root."
  type        = string

  validation {
    condition     = can(regex("^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$", var.tunnel_id))
    error_message = "tunnel_id must be a lowercase UUID."
  }
}

variable "frontend_hostname" {
  description = "Production frontend hostname routed through the tunnel."
  type        = string
}

variable "mcp_hostname" {
  description = "Production MCP hostname routed through the tunnel."
  type        = string
}

variable "www_hostname" {
  description = "Canonical www hostname redirected to the canonical frontend hostname."
  type        = string
}

variable "legacy_frontend_hostname" {
  description = "Legacy apex hostname redirected to the canonical frontend hostname."
  type        = string
}

variable "legacy_mcp_hostname" {
  description = "Compatibility MCP hostname routed through the production tunnel."
  type        = string
}

variable "legacy_www_hostname" {
  description = "Legacy www hostname redirected to the canonical frontend hostname."
  type        = string
}

variable "legacy_redirect_enabled" {
  description = "Whether legacy apex and WWW requests redirect to the canonical frontend."
  type        = bool
  default     = false
}

variable "cloudflare_api_token" {
  description = "Cloudflare API token used by Terraform."
  type        = string
  sensitive   = true
}

variable "cloudflare_zone_id" {
  description = "Cloudflare zone ID for getphrasely.com."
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
  description = "Production frontend hostname switched from Railway to the tunnel."
  type        = string
  default     = "getphrasely.com"
}

variable "mcp_hostname" {
  description = "Production MCP hostname switched from Railway to the tunnel."
  type        = string
  default     = "mcp.getphrasely.com"
}

variable "www_hostname" {
  description = "Legacy www hostname redirected to the canonical frontend hostname."
  type        = string
  default     = "www.getphrasely.com"
}

output "frontend_hostname" {
  description = "Frontend hostname routed through the Cloudflare Tunnel."
  value       = cloudflare_dns_record.frontend.name
}

output "mcp_hostname" {
  description = "MCP hostname routed through the Cloudflare Tunnel."
  value       = cloudflare_dns_record.mcp.name
}

output "www_hostname" {
  description = "WWW hostname redirected to the canonical frontend hostname."
  value       = cloudflare_dns_record.www.name
}

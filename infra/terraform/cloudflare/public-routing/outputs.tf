output "frontend_hostname" {
  description = "Frontend hostname routed through the Cloudflare Tunnel."
  value       = cloudflare_dns_record.canonical_frontend.name
}

output "mcp_hostname" {
  description = "MCP hostname routed through the Cloudflare Tunnel."
  value       = cloudflare_dns_record.canonical_mcp.name
}

output "www_hostname" {
  description = "WWW hostname redirected to the canonical frontend hostname."
  value       = cloudflare_dns_record.canonical_www.name
}

output "legacy_frontend_hostname" {
  description = "Legacy frontend hostname redirected to the canonical domain."
  value       = cloudflare_dns_record.legacy_frontend.name
}

output "legacy_mcp_hostname" {
  description = "Compatibility MCP hostname routed through the production tunnel."
  value       = cloudflare_dns_record.legacy_mcp.name
}

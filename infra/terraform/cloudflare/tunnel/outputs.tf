output "tunnel_id" {
  description = "Cloudflare Tunnel UUID used to retrieve the connector token."
  value       = cloudflare_zero_trust_tunnel_cloudflared.phrasely.id
}

output "tunnel_cname" {
  description = "Cloudflare-managed tunnel DNS target."
  value       = "${cloudflare_zero_trust_tunnel_cloudflared.phrasely.id}.cfargotunnel.com"
}

output "cloud_sql_private_route" {
  description = "Least-privilege Cloud SQL CIDR advertised through the tunnel and included by WARP."
  value       = cloudflare_zero_trust_tunnel_cloudflared_route.cloud_sql.network
}

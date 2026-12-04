output "load_balancer_ip" {
  description = "Private address of the regional internal Application Load Balancer."
  value       = google_compute_address.load_balancer.address
}

output "api_private_origin" {
  description = "Private HTTP origin used as the frontend API_HOST."
  value       = "http://${var.api_private_hostname}"
}

output "mcp_hostname" {
  description = "MCP host header routed to the MCP serverless NEG."
  value       = var.mcp_hostname
}

output "frontend_hostname" {
  description = "Frontend host header routed to the frontend serverless NEG."
  value       = var.frontend_hostname
}

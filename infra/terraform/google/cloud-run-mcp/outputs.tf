output "service_name" {
  description = "Cloud Run service name used by the deployment workflow."
  value       = google_cloud_run_v2_service.mcp.name
}

output "service_url" {
  description = "Generated private Cloud Run URL."
  value       = google_cloud_run_v2_service.mcp.uri
}

output "runtime_service_account" {
  description = "Identity used by running MCP instances."
  value       = google_service_account.mcp_runtime.email
}

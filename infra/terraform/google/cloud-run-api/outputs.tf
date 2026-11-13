output "service_name" {
  description = "Cloud Run service name used by the deployment workflow."
  value       = google_cloud_run_v2_service.api.name
}

output "service_url" {
  description = "Generated private Cloud Run URL."
  value       = google_cloud_run_v2_service.api.uri
}

output "runtime_service_account" {
  description = "Identity used by running API instances."
  value       = google_service_account.api_runtime.email
}

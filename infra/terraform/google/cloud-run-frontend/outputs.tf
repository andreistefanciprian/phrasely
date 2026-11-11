output "service_name" {
  description = "Cloud Run service name used by the deployment workflow."
  value       = google_cloud_run_v2_service.frontend.name
}

output "service_url" {
  description = "Generated Cloud Run URL."
  value       = google_cloud_run_v2_service.frontend.uri
}

output "runtime_service_account" {
  description = "Identity used by running frontend instances."
  value       = google_service_account.frontend_runtime.email
}

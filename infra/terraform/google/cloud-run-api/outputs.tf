output "service_name" {
  description = "Cloud Run service name used by the deployment workflow."
  value       = google_cloud_run_v2_service.api.name
}

output "service_url" {
  description = "Stable API workload identity audience retained for existing remote-state consumers."
  value       = var.service_identity_audience
}

output "service_identity_audience" {
  description = "Stable Cloud Run origin used as the Google ID-token audience; disabling the default URI does not change it."
  value       = var.service_identity_audience
}

output "runtime_service_account" {
  description = "Identity used by running API instances."
  value       = google_service_account.api_runtime.email
}

output "reviewer_login_enabled" {
  description = "Whether the API is configured for dedicated reviewer sign-in."
  value       = var.reviewer_login != null
}

output "repository_url" {
  description = "Artifact Registry Docker repository prefix."
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.docker.repository_id}"
}

output "docker_registry" {
  description = "Docker registry hostname passed to gcloud auth configure-docker."
  value       = "${var.region}-docker.pkg.dev"
}

output "workload_identity_provider" {
  description = "Full provider name passed to google-github-actions/auth."
  value       = google_iam_workload_identity_pool_provider.github.name
}

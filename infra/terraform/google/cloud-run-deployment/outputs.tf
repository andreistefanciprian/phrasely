output "deployer_service_account" {
  description = "Service account impersonated by GitHub Actions to deploy Cloud Run revisions."
  value       = google_service_account.github_deployer.email
}

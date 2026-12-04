output "api_secret_ids" {
  description = "API Secret Manager container IDs."
  value       = { for id, secret in google_secret_manager_secret.api : id => secret.secret_id }
}

output "connector_secret_ids" {
  description = "Infrastructure connector Secret Manager container IDs."
  value       = { for id, secret in google_secret_manager_secret.connector : id => secret.secret_id }
}

output "instance_name" {
  description = "Initial cloudflared connector VM."
  value       = google_compute_instance.cloudflared.name
}

output "instance_zone" {
  description = "Zone containing the initial connector."
  value       = google_compute_instance.cloudflared.zone
}

output "internal_ip" {
  description = "Private address of the connector VM."
  value       = google_compute_instance.cloudflared.network_interface[0].network_ip
}

output "runtime_service_account" {
  description = "Connector VM runtime identity."
  value       = google_service_account.cloudflared.email
}

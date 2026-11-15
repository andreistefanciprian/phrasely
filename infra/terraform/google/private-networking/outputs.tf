output "network_name" {
  description = "VPC name used by Cloud Run Direct VPC egress."
  value       = google_compute_network.private.name
}

output "network_id" {
  description = "VPC resource ID used by downstream routing and database roots."
  value       = google_compute_network.private.id
}

output "application_subnetwork_name" {
  description = "Application subnet used by Cloud Run Direct VPC egress."
  value       = google_compute_subnetwork.application.name
}

output "application_subnetwork_id" {
  description = "Application subnet resource ID used by the internal load balancer."
  value       = google_compute_subnetwork.application.id
}

output "private_dns_zone_name" {
  description = "Private Cloud DNS managed-zone name used by service-routing records."
  value       = google_dns_managed_zone.private.name
}

output "private_services_connection" {
  description = "Private Service Access connection used by Cloud SQL."
  value       = google_service_networking_connection.private_services.peering
}

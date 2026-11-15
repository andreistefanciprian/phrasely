output "load_balancer_ip" {
  description = "Private address of the regional internal Application Load Balancer."
  value       = google_compute_address.load_balancer.address
}

output "api_private_origin" {
  description = "Private HTTP origin used as the frontend API_HOST."
  value       = "http://${var.api_private_hostname}"
}

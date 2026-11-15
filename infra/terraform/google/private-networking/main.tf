resource "google_project_service" "compute" {
  project            = var.project_id
  service            = "compute.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "dns" {
  project            = var.project_id
  service            = "dns.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "service_networking" {
  project            = var.project_id
  service            = "servicenetworking.googleapis.com"
  disable_on_destroy = false
}

resource "google_compute_network" "private" {
  project                 = var.project_id
  name                    = var.network_name
  auto_create_subnetworks = false
  routing_mode            = "REGIONAL"
  depends_on              = [google_project_service.compute]
}

resource "google_compute_subnetwork" "application" {
  project                  = var.project_id
  name                     = var.application_subnetwork_name
  region                   = var.region
  network                  = google_compute_network.private.id
  ip_cidr_range            = var.application_subnetwork_cidr
  private_ip_google_access = true
}

resource "google_compute_subnetwork" "proxy" {
  project       = var.project_id
  name          = var.proxy_subnetwork_name
  region        = var.region
  network       = google_compute_network.private.id
  ip_cidr_range = var.proxy_subnetwork_cidr
  purpose       = "REGIONAL_MANAGED_PROXY"
  role          = "ACTIVE"
}

resource "google_compute_global_address" "private_services" {
  project       = var.project_id
  name          = var.private_services_range_name
  purpose       = "VPC_PEERING"
  address_type  = "INTERNAL"
  prefix_length = var.private_services_prefix_length
  network       = google_compute_network.private.id
}

resource "google_service_networking_connection" "private_services" {
  network                 = google_compute_network.private.id
  service                 = "servicenetworking.googleapis.com"
  reserved_peering_ranges = [google_compute_global_address.private_services.name]
  depends_on              = [google_project_service.service_networking]
}

resource "google_dns_managed_zone" "private" {
  project     = var.project_id
  name        = var.private_dns_zone_name
  dns_name    = var.private_dns_domain
  description = "Private Phrasely service discovery; the public parent zone remains in Cloudflare."
  visibility  = "private"

  private_visibility_config {
    networks {
      network_url = google_compute_network.private.id
    }
  }

  depends_on = [google_project_service.dns]
}

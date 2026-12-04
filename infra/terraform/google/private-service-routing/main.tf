data "terraform_remote_state" "api" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.api_state_prefix
  }
}

data "terraform_remote_state" "private_networking" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_networking_state_prefix
  }
}

data "terraform_remote_state" "mcp" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.mcp_state_prefix
  }
}

data "terraform_remote_state" "frontend" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.frontend_state_prefix
  }
}

resource "google_compute_address" "load_balancer" {
  project      = var.project_id
  name         = "phrasely-internal-lb"
  region       = var.region
  address_type = "INTERNAL"
  subnetwork   = data.terraform_remote_state.private_networking.outputs.application_subnetwork_id
}

resource "google_compute_region_network_endpoint_group" "api" {
  project               = var.project_id
  name                  = "api-serverless-neg"
  region                = var.region
  network_endpoint_type = "SERVERLESS"

  cloud_run {
    service = data.terraform_remote_state.api.outputs.service_name
  }
}

resource "google_compute_region_backend_service" "api" {
  project               = var.project_id
  name                  = "api-internal"
  region                = var.region
  protocol              = "HTTP"
  load_balancing_scheme = "INTERNAL_MANAGED"

  backend {
    group = google_compute_region_network_endpoint_group.api.id
  }

  log_config {
    enable      = true
    sample_rate = 1
  }
}

resource "google_compute_region_network_endpoint_group" "mcp" {
  project               = var.project_id
  name                  = "mcp-serverless-neg"
  region                = var.region
  network_endpoint_type = "SERVERLESS"

  cloud_run {
    service = data.terraform_remote_state.mcp.outputs.service_name
  }
}

resource "google_compute_region_backend_service" "mcp" {
  project               = var.project_id
  name                  = "mcp-internal"
  region                = var.region
  protocol              = "HTTP"
  load_balancing_scheme = "INTERNAL_MANAGED"

  backend {
    group = google_compute_region_network_endpoint_group.mcp.id
  }

  log_config {
    enable      = true
    sample_rate = 1
  }
}

resource "google_compute_region_network_endpoint_group" "frontend" {
  project               = var.project_id
  name                  = "frontend-serverless-neg"
  region                = var.region
  network_endpoint_type = "SERVERLESS"

  cloud_run {
    service = data.terraform_remote_state.frontend.outputs.service_name
  }
}

resource "google_compute_region_backend_service" "frontend" {
  project               = var.project_id
  name                  = "frontend-internal"
  region                = var.region
  protocol              = "HTTP"
  load_balancing_scheme = "INTERNAL_MANAGED"

  backend {
    group = google_compute_region_network_endpoint_group.frontend.id
  }

  log_config {
    enable      = true
    sample_rate = 1
  }
}

resource "google_compute_region_url_map" "private" {
  project         = var.project_id
  name            = "phrasely-internal"
  region          = var.region
  default_service = google_compute_region_backend_service.api.id

  host_rule {
    hosts        = [var.api_private_hostname]
    path_matcher = "api"
  }

  host_rule {
    hosts        = [var.mcp_hostname]
    path_matcher = "mcp"
  }

  host_rule {
    hosts        = [var.frontend_hostname]
    path_matcher = "frontend"
  }

  path_matcher {
    name            = "api"
    default_service = google_compute_region_backend_service.api.id
  }


  path_matcher {
    name            = "mcp"
    default_service = google_compute_region_backend_service.mcp.id
  }

  path_matcher {
    name            = "frontend"
    default_service = google_compute_region_backend_service.frontend.id
  }
}

resource "google_compute_region_target_http_proxy" "private" {
  project = var.project_id
  name    = "phrasely-internal"
  region  = var.region
  url_map = google_compute_region_url_map.private.id
}

resource "google_compute_forwarding_rule" "private" {
  project               = var.project_id
  name                  = "phrasely-internal"
  region                = var.region
  load_balancing_scheme = "INTERNAL_MANAGED"
  network               = data.terraform_remote_state.private_networking.outputs.network_id
  subnetwork            = data.terraform_remote_state.private_networking.outputs.application_subnetwork_id
  ip_address            = google_compute_address.load_balancer.id
  ip_protocol           = "TCP"
  port_range            = "80"
  target                = google_compute_region_target_http_proxy.private.id
}

resource "google_dns_record_set" "api" {
  project      = var.project_id
  managed_zone = data.terraform_remote_state.private_networking.outputs.private_dns_zone_name
  name         = "${var.api_private_hostname}."
  type         = "A"
  ttl          = 300
  rrdatas      = [google_compute_address.load_balancer.address]
}

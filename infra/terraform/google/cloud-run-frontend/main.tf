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

resource "google_service_account" "frontend_runtime" {
  project      = var.project_id
  account_id   = "frontend-run"
  display_name = "Frontend Cloud Run runtime"
  description  = "Runtime identity for the frontend service. It has no project roles."
}

resource "google_service_account_iam_member" "deployer_can_use_runtime" {
  service_account_id = google_service_account.frontend_runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${var.deployer_service_account_email}"
}

resource "google_cloud_run_v2_service" "frontend" {
  project              = var.project_id
  name                 = var.service_name
  location             = var.region
  deletion_protection  = var.deletion_protection
  default_uri_disabled = true
  ingress              = "INGRESS_TRAFFIC_INTERNAL_ONLY"
  invoker_iam_disabled = true

  labels = {
    environment = var.environment
    service     = "frontend"
  }

  template {
    service_account = google_service_account.frontend_runtime.email

    vpc_access {
      egress = "PRIVATE_RANGES_ONLY"

      network_interfaces {
        network    = data.terraform_remote_state.private_networking.outputs.network_name
        subnetwork = data.terraform_remote_state.private_networking.outputs.application_subnetwork_name
      }
    }

    scaling {
      min_instance_count = 0
      max_instance_count = var.max_instance_count
    }

    containers {
      image = var.initial_image

      ports {
        container_port = 3000
      }

      resources {
        limits = {
          cpu    = "1"
          memory = "256Mi"
        }
        cpu_idle = true
      }

      env {
        name  = "API_HOST"
        value = "http://${var.api_private_hostname}"
      }

      env {
        name  = "API_IDENTITY_AUDIENCE"
        value = data.terraform_remote_state.api.outputs.service_url
      }

      env {
        name  = "AUDIO_PUBLIC_BASE_URL"
        value = var.audio_public_base_url
      }

      env {
        name  = "LOG_LEVEL"
        value = "DEBUG"
      }

      dynamic "env" {
        for_each = try(data.terraform_remote_state.api.outputs.reviewer_login_enabled, false) ? [true] : []
        content {
          name  = "REVIEWER_LOGIN_ENABLED"
          value = "true"
        }
      }

      startup_probe {
        initial_delay_seconds = 0
        timeout_seconds       = 2
        period_seconds        = 5
        failure_threshold     = 6

        http_get {
          path = "/health"
          port = 3000
        }
      }
    }
  }

  lifecycle {
    # Terraform owns the service configuration. GitHub Actions owns the
    # deployed application version and updates only this image field.
    ignore_changes = [template[0].containers[0].image]
  }
}

resource "google_cloud_run_v2_service_iam_member" "frontend_invoker" {
  project  = var.project_id
  location = var.region
  name     = data.terraform_remote_state.api.outputs.service_name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.frontend_runtime.email}"
}

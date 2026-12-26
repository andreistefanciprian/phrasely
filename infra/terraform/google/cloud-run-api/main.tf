data "terraform_remote_state" "private_networking" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_networking_state_prefix
  }
}

locals {
  required_secrets = {
    DATABASE_URL = var.database_url_secret_id
    JWT_SECRET   = var.jwt_secret_id
  }
  all_secrets = merge(local.required_secrets, var.secret_environment_variables, var.reviewer_login == null ? {} : {
    REVIEWER_PASSWORD_HASH = "api-reviewer-password-hash"
  })

  plain_environment_variables = merge({
    BASE_URL            = var.base_url
    EMAIL_FROM          = var.email_from
    ELEVENLABS_MODEL_ID = var.elevenlabs_model_id
    ELEVENLABS_VOICE_ID = var.elevenlabs_voice_id
    LOG_LEVEL           = var.log_level
    R2_BUCKET           = var.r2_bucket
    R2_ENDPOINT         = var.r2_endpoint
    }, var.reviewer_login == null ? {} : {
    REVIEWER_USER_ID = var.reviewer_login.user_id
  })

  secret_versions = merge({
    DATABASE_URL = var.database_url_secret_version
    }, var.reviewer_login == null ? {} : {
    REVIEWER_PASSWORD_HASH = var.reviewer_login.password_hash_secret_version
  })
}

resource "google_service_account" "api_runtime" {
  project      = var.project_id
  account_id   = "api-run"
  display_name = "API Cloud Run runtime"
  description  = "Runtime identity for the private API service."
}

resource "google_service_account_iam_member" "deployer_can_use_runtime" {
  service_account_id = google_service_account.api_runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${var.deployer_service_account_email}"
}

resource "google_secret_manager_secret_iam_member" "runtime_secret_accessor" {
  for_each = toset(values(local.all_secrets))

  project   = var.project_id
  secret_id = each.value
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.api_runtime.email}"
}

resource "google_cloud_run_v2_service" "api" {
  project              = var.project_id
  name                 = var.service_name
  location             = var.region
  deletion_protection  = var.deletion_protection
  default_uri_disabled = true
  ingress              = "INGRESS_TRAFFIC_INTERNAL_ONLY"
  invoker_iam_disabled = false

  labels = {
    environment = var.environment
    service     = "api"
  }

  template {
    service_account = google_service_account.api_runtime.email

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
        container_port = 8080
      }

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
        cpu_idle = true
      }

      dynamic "env" {
        for_each = local.plain_environment_variables
        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = local.all_secrets
        content {
          name = env.key
          value_source {
            secret_key_ref {
              secret  = env.value
              version = lookup(local.secret_versions, env.key, "latest")
            }
          }
        }
      }

      startup_probe {
        initial_delay_seconds = 0
        timeout_seconds       = 2
        period_seconds        = 5
        failure_threshold     = 12

        http_get {
          path = "/health"
          port = 8080
        }
      }
    }
  }

  lifecycle {
    # Terraform owns the service configuration. GitHub Actions owns the
    # deployed application version and updates only this image field.
    ignore_changes = [template[0].containers[0].image]
  }

  depends_on = [google_secret_manager_secret_iam_member.runtime_secret_accessor]
}

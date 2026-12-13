data "terraform_remote_state" "private_networking" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_networking_state_prefix
  }
}

locals {
  secrets = {
    DATABASE_URL   = var.database_url_secret_id
    RESEND_API_KEY = var.resend_api_key_secret_id
  }
}

resource "google_project_service" "run" {
  project            = var.project_id
  service            = "run.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "cloud_scheduler" {
  project            = var.project_id
  service            = "cloudscheduler.googleapis.com"
  disable_on_destroy = false
}

resource "google_service_account" "phrase_digest_runtime" {
  project      = var.project_id
  account_id   = "phrase-digest-run"
  display_name = "Phrase Digest Cloud Run runtime"
  description  = "Runtime identity for Phrase Digest job executions."
}

resource "google_service_account" "phrase_digest_scheduler" {
  project      = var.project_id
  account_id   = "phrase-digest-scheduler"
  display_name = "Phrase Digest scheduler"
  description  = "Identity used only by Cloud Scheduler to execute the Phrase Digest job."
}

resource "google_service_account_iam_member" "deployer_can_use_runtime" {
  service_account_id = google_service_account.phrase_digest_runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${var.deployer_service_account_email}"
}

resource "google_secret_manager_secret_iam_member" "runtime_secret_accessor" {
  for_each = toset(values(local.secrets))

  project   = var.project_id
  secret_id = each.value
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.phrase_digest_runtime.email}"
}

resource "google_cloud_run_v2_job" "phrase_digest" {
  project             = var.project_id
  name                = var.job_name
  location            = var.region
  deletion_protection = var.deletion_protection

  labels = {
    environment = var.environment
    service     = "phrase-digest"
  }

  template {
    parallelism = 1
    task_count  = 1

    template {
      service_account = google_service_account.phrase_digest_runtime.email
      max_retries     = 0
      timeout         = var.task_timeout

      vpc_access {
        egress = "PRIVATE_RANGES_ONLY"

        network_interfaces {
          network    = data.terraform_remote_state.private_networking.outputs.network_name
          subnetwork = data.terraform_remote_state.private_networking.outputs.application_subnetwork_name
        }
      }

      containers {
        image = var.initial_image

        resources {
          limits = {
            cpu    = "1"
            memory = "512Mi"
          }
        }

        env {
          name  = "BASE_URL"
          value = var.base_url
        }

        env {
          name  = "EMAIL_FROM"
          value = var.email_from
        }

        env {
          name  = "LOG_LEVEL"
          value = var.log_level
        }

        dynamic "env" {
          for_each = local.secrets
          content {
            name = env.key
            value_source {
              secret_key_ref {
                secret  = env.value
                version = "latest"
              }
            }
          }
        }
      }
    }
  }

  lifecycle {
    # Terraform owns the job configuration. GitHub Actions owns the deployed
    # application version and updates only this image field.
    ignore_changes = [template[0].template[0].containers[0].image]
  }

  depends_on = [
    google_project_service.run,
    google_secret_manager_secret_iam_member.runtime_secret_accessor,
  ]
}

resource "google_cloud_run_v2_job_iam_member" "scheduler_invoker" {
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_job.phrase_digest.name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.phrase_digest_scheduler.email}"
}

resource "google_cloud_scheduler_job" "phrase_digest" {
  project     = var.project_id
  region      = var.region
  name        = var.scheduler_name
  description = "Runs the Phrase Digest Cloud Run job. Terraform controls whether the trigger is paused."
  schedule    = var.scheduler_schedule
  time_zone   = var.scheduler_time_zone
  paused      = var.scheduler_paused

  retry_config {
    retry_count = 0
  }

  http_target {
    http_method = "POST"
    uri         = "https://run.googleapis.com/v2/projects/${var.project_id}/locations/${var.region}/jobs/${google_cloud_run_v2_job.phrase_digest.name}:run"
    body        = base64encode("{}")

    headers = {
      "Content-Type" = "application/json"
    }

    oauth_token {
      service_account_email = google_service_account.phrase_digest_scheduler.email
    }
  }

  depends_on = [
    google_project_service.cloud_scheduler,
    google_cloud_run_v2_job_iam_member.scheduler_invoker,
  ]
}

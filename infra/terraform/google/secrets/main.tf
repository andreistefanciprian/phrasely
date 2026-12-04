resource "google_project_service" "secret_manager" {
  project = var.project_id
  service = "secretmanager.googleapis.com"

  disable_on_destroy = false
}

resource "google_secret_manager_secret" "api" {
  for_each = var.api_secret_ids

  project   = var.project_id
  secret_id = each.value

  labels = {
    environment = var.environment
    service     = "api"
  }

  replication {
    auto {}
  }

  lifecycle {
    prevent_destroy = true
  }

  depends_on = [google_project_service.secret_manager]
}

resource "google_secret_manager_secret" "connector" {
  for_each = var.connector_secret_ids

  project   = var.project_id
  secret_id = each.value

  labels = {
    environment = var.environment
    service     = "connector"
  }

  replication {
    auto {}
  }

  lifecycle {
    prevent_destroy = true
  }

  depends_on = [google_project_service.secret_manager]
}

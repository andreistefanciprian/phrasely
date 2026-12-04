data "terraform_remote_state" "private_networking" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_networking_state_prefix
  }
}

data "terraform_remote_state" "secrets" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.secrets_state_prefix
  }
}

locals {
  tunnel_token_secret_id = data.terraform_remote_state.secrets.outputs.connector_secret_ids[var.tunnel_token_secret_id]
}

resource "google_service_account" "cloudflared" {
  project      = var.project_id
  account_id   = "cloudflared-run"
  display_name = "Cloudflare Tunnel connector"
  description  = "Runtime identity for the private cloudflared connector VM."
}

resource "google_secret_manager_secret_iam_member" "cloudflared_token_accessor" {
  project   = var.project_id
  secret_id = local.tunnel_token_secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.cloudflared.email}"
}

resource "google_secret_manager_secret_version" "cloudflared_token" {
  secret                 = local.tunnel_token_secret_id
  secret_data_wo         = var.cloudflare_tunnel_token
  secret_data_wo_version = var.tunnel_token_version
  deletion_policy        = "DISABLE"
}

resource "google_compute_router" "cloudflared" {
  project = var.project_id
  name    = "cloudflared-egress"
  region  = var.region
  network = data.terraform_remote_state.private_networking.outputs.network_id
}

resource "google_compute_router_nat" "cloudflared" {
  project                            = var.project_id
  name                               = "cloudflared-egress"
  router                             = google_compute_router.cloudflared.name
  region                             = var.region
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "LIST_OF_SUBNETWORKS"

  subnetwork {
    name                    = data.terraform_remote_state.private_networking.outputs.application_subnetwork_id
    source_ip_ranges_to_nat = ["ALL_IP_RANGES"]
  }

  log_config {
    enable = true
    filter = "ERRORS_ONLY"
  }
}

resource "google_compute_instance" "cloudflared" {
  project                   = var.project_id
  name                      = "cloudflared-connector-1"
  zone                      = var.zone
  machine_type              = var.machine_type
  allow_stopping_for_update = true
  deletion_protection       = true
  tags                      = ["cloudflared-connector"]

  labels = {
    environment = "production"
    service     = "cloudflared"
  }

  boot_disk {
    initialize_params {
      image = "projects/debian-cloud/global/images/family/debian-12"
      size  = 10
      type  = "pd-balanced"
    }
  }

  network_interface {
    subnetwork = data.terraform_remote_state.private_networking.outputs.application_subnetwork_id
  }

  service_account {
    email  = google_service_account.cloudflared.email
    scopes = ["https://www.googleapis.com/auth/cloud-platform"]
  }

  metadata = {
    enable-oslogin         = "TRUE"
    block-project-ssh-keys = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/bin/bash
    set -euo pipefail

    readonly PACKAGE=/tmp/cloudflared.deb
    curl --fail --location --silent --show-error \
      --output "$PACKAGE" \
      "https://github.com/cloudflare/cloudflared/releases/download/${var.cloudflared_version}/cloudflared-linux-amd64.deb"
    echo "${var.cloudflared_deb_sha256}  $PACKAGE" | sha256sum --check --strict
    dpkg --install "$PACKAGE"
    rm --force "$PACKAGE"

    install --directory --mode=0700 /run/cloudflared
    ACCESS_TOKEN=$(curl --fail --silent --show-error \
      --header 'Metadata-Flavor: Google' \
      'http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token' | \
      python3 -c 'import json,sys; print(json.load(sys.stdin)["access_token"])')
    curl --fail --silent --show-error \
      --header "Authorization: Bearer $ACCESS_TOKEN" \
      "https://secretmanager.googleapis.com/v1/projects/${var.project_id}/secrets/${local.tunnel_token_secret_id}/versions/latest:access" | \
      python3 -c 'import base64,json,sys; print(base64.b64decode(json.load(sys.stdin)["payload"]["data"]).decode(), end="")' \
      > /run/cloudflared/token
    chmod 0400 /run/cloudflared/token
    unset ACCESS_TOKEN

    cat >/etc/systemd/system/cloudflared.service <<'UNIT'
    [Unit]
    Description=Cloudflare Tunnel connector
    After=network-online.target
    Wants=network-online.target

    [Service]
    Type=notify
    ExecStart=/usr/bin/cloudflared tunnel --no-autoupdate --metrics 127.0.0.1:20241 run --token-file /run/cloudflared/token
    Restart=always
    RestartSec=5s
    User=root

    [Install]
    WantedBy=multi-user.target
    UNIT

    systemctl daemon-reload
    systemctl enable --now cloudflared.service
  EOT

  depends_on = [
    google_compute_router_nat.cloudflared,
    google_secret_manager_secret_iam_member.cloudflared_token_accessor,
    google_secret_manager_secret_version.cloudflared_token,
  ]
}

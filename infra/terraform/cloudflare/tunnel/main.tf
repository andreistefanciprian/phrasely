data "terraform_remote_state" "private_service_routing" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_service_routing_state_prefix
  }
}

data "terraform_remote_state" "cloud_sql" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.cloud_sql_state_prefix
  }
}

locals {
  load_balancer_origin = "http://${data.terraform_remote_state.private_service_routing.outputs.load_balancer_ip}"
  database_network     = "${data.terraform_remote_state.cloud_sql.outputs.private_ip_address}/32"
}

resource "cloudflare_zero_trust_tunnel_cloudflared" "phrasely" {
  account_id = var.cloudflare_account_id
  name       = var.tunnel_name
  config_src = "cloudflare"
}

resource "cloudflare_zero_trust_tunnel_cloudflared_config" "phrasely" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.phrasely.id

  config = {
    ingress = [
      {
        hostname = var.frontend_hostname
        service  = local.load_balancer_origin
        origin_request = {
          http_host_header = var.frontend_hostname
        }
      },
      {
        hostname = var.mcp_hostname
        service  = local.load_balancer_origin
        origin_request = {
          http_host_header = var.mcp_hostname
        }
      },
      {
        service = "http_status:404"
      },
    ]
  }
}

resource "cloudflare_zero_trust_tunnel_cloudflared_route" "cloud_sql" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.phrasely.id
  network    = local.database_network
  comment    = "Phrasely Cloud SQL private address"
}

resource "cloudflare_zero_trust_device_default_profile" "phrasely" {
  account_id = var.cloudflare_account_id

  service_mode_v2 = {
    mode = "warp"
  }

  include = [
    {
      address     = local.database_network
      description = "Phrasely Cloud SQL private address"
    },
  ]

  depends_on = [cloudflare_zero_trust_tunnel_cloudflared_route.cloud_sql]
}

resource "cloudflare_zero_trust_device_default_profile_local_domain_fallback" "phrasely" {
  account_id = var.cloudflare_account_id
  domains    = []

  depends_on = [cloudflare_zero_trust_device_default_profile.phrasely]
}

# The default WARP profile and its fallback-domain list are Cloudflare account
# singletons. Their former Terraform state is inaccessible and cannot be
# applied again; importing makes this root the sole active owner.
import {
  to = cloudflare_zero_trust_device_default_profile.phrasely
  id = var.cloudflare_account_id
}

import {
  to = cloudflare_zero_trust_device_default_profile_local_domain_fallback.phrasely
  id = var.cloudflare_account_id
}

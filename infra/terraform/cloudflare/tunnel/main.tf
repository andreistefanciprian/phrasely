data "terraform_remote_state" "private_service_routing" {
  backend = "gcs"

  config = {
    bucket = var.terraform_state_bucket
    prefix = var.private_service_routing_state_prefix
  }
}

locals {
  load_balancer_origin = "http://${data.terraform_remote_state.private_service_routing.outputs.load_balancer_ip}"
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

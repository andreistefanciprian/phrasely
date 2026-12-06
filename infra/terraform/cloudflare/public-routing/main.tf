locals {
  tunnel_cname      = "${var.tunnel_id}.cfargotunnel.com"
  terraform_comment = "Managed by Terraform"
}

resource "cloudflare_dns_record" "frontend" {
  zone_id = var.cloudflare_zone_id
  name    = var.frontend_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "mcp" {
  zone_id = var.cloudflare_zone_id
  name    = var.mcp_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "www" {
  zone_id = var.cloudflare_zone_id
  name    = var.www_hostname
  type    = "CNAME"
  content = var.frontend_hostname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_ruleset" "www_redirect" {
  zone_id     = var.cloudflare_zone_id
  name        = "Phrasely canonical host redirects"
  description = "Managed by Terraform. Redirects the www hostname to the canonical apex hostname."
  kind        = "zone"
  phase       = "http_request_dynamic_redirect"

  rules = [
    {
      action      = "redirect"
      description = "Redirect www to the canonical frontend hostname"
      enabled     = true
      expression  = "(http.host eq \"${var.www_hostname}\")"
      ref         = "redirect_www_to_apex"
      action_parameters = {
        from_value = {
          status_code = 301
          target_url = {
            expression = "concat(\"https://${var.frontend_hostname}\", http.request.uri.path)"
          }
          preserve_query_string = true
        }
      }
    },
  ]
}

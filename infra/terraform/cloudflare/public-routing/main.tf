locals {
  tunnel_cname      = "${var.tunnel_id}.cfargotunnel.com"
  terraform_comment = "Managed by Terraform"
}

resource "cloudflare_dns_record" "legacy_frontend" {
  zone_id = var.legacy_zone_id
  name    = var.legacy_frontend_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "legacy_mcp" {
  zone_id = var.legacy_zone_id
  name    = var.legacy_mcp_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "legacy_www" {
  zone_id = var.legacy_zone_id
  name    = var.legacy_www_hostname
  type    = "CNAME"
  content = var.legacy_frontend_hostname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "canonical_frontend" {
  zone_id = var.canonical_zone_id
  name    = var.frontend_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "canonical_mcp" {
  zone_id = var.canonical_zone_id
  name    = var.mcp_hostname
  type    = "CNAME"
  content = local.tunnel_cname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_dns_record" "canonical_www" {
  zone_id = var.canonical_zone_id
  name    = var.www_hostname
  type    = "CNAME"
  content = var.frontend_hostname
  proxied = true
  ttl     = 1
  comment = local.terraform_comment
}

resource "cloudflare_ruleset" "canonical_www_redirect" {
  zone_id     = var.canonical_zone_id
  name        = "Living Vocabulary canonical host redirects"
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


resource "cloudflare_ruleset" "legacy_redirect" {
  zone_id = var.legacy_zone_id
  # Keep the existing immutable provider name so the moved legacy ruleset is
  # updated in place instead of destroyed when adopting the compatibility zone.
  name        = "Phrasely canonical host redirects"
  description = "Managed by Terraform. Redirects legacy website hostnames to the canonical domain."
  kind        = "zone"
  phase       = "http_request_dynamic_redirect"

  rules = [
    {
      action      = "redirect"
      description = "Keep compatibility WWW canonicalized to the compatibility apex when redirects are disabled"
      enabled     = !var.legacy_redirect_enabled
      expression  = "(http.host eq \"${var.legacy_www_hostname}\")"
      ref         = "redirect_www_to_apex"
      action_parameters = {
        from_value = {
          status_code = 301
          target_url = {
            expression = "concat(\"https://${var.legacy_frontend_hostname}\", http.request.uri.path)"
          }
          preserve_query_string = true
        }
      }
    },
    {
      action      = "redirect"
      description = "Redirect legacy website hosts to the canonical frontend hostname"
      enabled     = var.legacy_redirect_enabled
      expression  = "(http.host eq \"${var.legacy_frontend_hostname}\") or (http.host eq \"${var.legacy_www_hostname}\")"
      ref         = "redirect_legacy_website_to_canonical"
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

moved {
  from = cloudflare_dns_record.frontend
  to   = cloudflare_dns_record.legacy_frontend
}

moved {
  from = cloudflare_dns_record.mcp
  to   = cloudflare_dns_record.legacy_mcp
}

moved {
  from = cloudflare_dns_record.www
  to   = cloudflare_dns_record.legacy_www
}

moved {
  from = cloudflare_ruleset.www_redirect
  to   = cloudflare_ruleset.legacy_redirect
}

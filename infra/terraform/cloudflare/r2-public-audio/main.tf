resource "cloudflare_r2_bucket" "landing_audio" {
  account_id    = var.cloudflare_account_id
  name          = var.public_r2_bucket_name
  location      = "apac"
  storage_class = "Standard"
}

resource "cloudflare_r2_custom_domain" "landing_audio" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.landing_audio.name
  domain      = var.legacy_public_hostname
  enabled     = true
  zone_id     = var.legacy_zone_id
}

resource "cloudflare_r2_custom_domain" "canonical_landing_audio" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.landing_audio.name
  domain      = var.public_hostname
  enabled     = true
  zone_id     = var.canonical_zone_id
}

resource "cloudflare_r2_managed_domain" "landing_audio" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.landing_audio.name
  enabled     = false
}

resource "cloudflare_ruleset" "landing_audio_cache" {
  zone_id = var.legacy_zone_id
  # Keep the existing immutable provider name so the legacy ruleset updates
  # in place rather than being replaced when adopting the compatibility zone.
  name        = "Phrasely cache policy"
  description = "Caches compatibility landing audio and bypasses cache for compatibility MCP and OAuth traffic."
  kind        = "zone"
  phase       = "http_request_cache_settings"

  rules = [
    {
      action      = "set_cache_settings"
      description = "Bypass cache for MCP and OAuth traffic"
      enabled     = true
      expression  = "(http.host eq \"${var.legacy_mcp_hostname}\") or (http.host eq \"${var.legacy_frontend_hostname}\" and http.request.uri.path eq \"/authorize\")"
      ref         = "bypass_mcp_cache"
      action_parameters = {
        cache = false
      }
    },
    {
      action      = "set_cache_settings"
      description = "Cache public landing-page audio at the edge"
      enabled     = true
      expression  = "(http.host eq \"${var.legacy_public_hostname}\")"
      ref         = "cache_public_landing_audio"
      action_parameters = {
        cache = true
        edge_ttl = {
          mode    = "override_origin"
          default = var.edge_ttl_seconds
        }
      }
    },
  ]
}

resource "cloudflare_ruleset" "canonical_cache" {
  zone_id     = var.canonical_zone_id
  name        = "Living Vocabulary cache policy"
  description = "Caches immutable landing audio and explicitly bypasses cache for MCP and OAuth traffic."
  kind        = "zone"
  phase       = "http_request_cache_settings"

  rules = [
    {
      action      = "set_cache_settings"
      description = "Bypass cache for MCP and OAuth traffic"
      enabled     = true
      expression  = "(http.host eq \"${var.mcp_hostname}\") or (http.host eq \"${var.frontend_hostname}\" and http.request.uri.path eq \"/authorize\")"
      ref         = "bypass_mcp_cache"
      action_parameters = {
        cache = false
      }
    },
    {
      action      = "set_cache_settings"
      description = "Cache public landing-page audio at the edge"
      enabled     = true
      expression  = "(http.host eq \"${var.public_hostname}\")"
      ref         = "cache_public_landing_audio"
      action_parameters = {
        cache = true
        edge_ttl = {
          mode    = "override_origin"
          default = var.edge_ttl_seconds
        }
      }
    },
  ]
}

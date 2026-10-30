resource "cloudflare_r2_bucket" "landing_audio" {
  account_id    = var.cloudflare_account_id
  name          = var.public_r2_bucket_name
  location      = "apac"
  storage_class = "Standard"
}

resource "cloudflare_r2_custom_domain" "landing_audio" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.landing_audio.name
  domain      = var.public_hostname
  enabled     = true
  zone_id     = var.cloudflare_zone_id
}

resource "cloudflare_r2_managed_domain" "landing_audio" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.landing_audio.name
  enabled     = false
}

resource "cloudflare_ruleset" "landing_audio_cache" {
  zone_id     = var.cloudflare_zone_id
  name        = "Landing audio cache"
  description = "Caches immutable landing-page audio on its dedicated hostname."
  kind        = "zone"
  phase       = "http_request_cache_settings"

  rules = [{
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
  }]
}

output "r2_bucket_name" {
  description = "Name of the public landing-audio R2 bucket."
  value       = cloudflare_r2_bucket.landing_audio.name
}

output "r2_s3_endpoint" {
  description = "Account-scoped R2 S3 API endpoint for the external publisher."
  value       = "https://${var.cloudflare_account_id}.r2.cloudflarestorage.com"
}

output "public_audio_base_url" {
  description = "Public base URL from which the frontend will serve landing audio."
  value       = "https://${var.public_hostname}"
}

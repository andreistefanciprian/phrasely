variable "project_id" {
  description = "Google Cloud project that owns the Cloud Run service."
  type        = string
}

variable "region" {
  description = "Google Cloud region for the Cloud Run service."
  type        = string
}

variable "environment" {
  description = "Environment label applied to the Cloud Run service."
  type        = string
  default     = "production"
}

variable "service_name" {
  description = "Cloud Run API service name."
  type        = string
  default     = "api"
}

variable "initial_image" {
  description = "Existing versioned Artifact Registry image used to create the service. GitHub Actions manages later image changes."
  type        = string

  validation {
    condition = (
      can(regex("(@sha256:[0-9a-f]{64}|:[^/:]+)$", var.initial_image)) &&
      !endswith(lower(var.initial_image), ":latest")
    )
    error_message = "initial_image must use an explicit non-latest tag or SHA-256 digest."
  }
}

variable "deployer_service_account_email" {
  description = "Shared GitHub Cloud Run deployer service account created by the cloud-run-deployment root."
  type        = string
}

variable "database_url_secret_id" {
  description = "Existing Secret Manager secret ID containing DATABASE_URL."
  type        = string
}

variable "jwt_secret_id" {
  description = "Existing Secret Manager secret ID containing JWT_SECRET."
  type        = string
}

variable "secret_environment_variables" {
  description = "Optional API environment variable names mapped to existing Secret Manager secret IDs."
  type        = map(string)
  default     = {}

  validation {
    condition = alltrue([
      for name in keys(var.secret_environment_variables) : contains([
        "ELEVENLABS_API_KEY",
        "OPENAI_API_KEY",
        "R2_ACCESS_KEY_ID",
        "R2_SECRET_ACCESS_KEY",
        "RESEND_API_KEY",
      ], name)
    ])
    error_message = "secret_environment_variables contains an unsupported API environment variable name."
  }
}

variable "base_url" {
  description = "Public frontend origin used in magic links."
  type        = string

  validation {
    condition     = can(regex("^https://[^/]+$", var.base_url))
    error_message = "base_url must be an HTTPS origin without a trailing slash or path."
  }
}

variable "email_from" {
  description = "Sender address used when RESEND_API_KEY is configured."
  type        = string
  default     = ""
}

variable "elevenlabs_voice_id" {
  description = "ElevenLabs voice used for phrase audio."
  type        = string
  default     = ""
}

variable "elevenlabs_model_id" {
  description = "ElevenLabs model included in the phrase-audio cache identity."
  type        = string
  default     = ""
}

variable "r2_endpoint" {
  description = "Cloudflare R2 S3-compatible endpoint."
  type        = string
  default     = ""
}

variable "r2_bucket" {
  description = "Private phrase-audio R2 bucket."
  type        = string
  default     = ""
}

variable "max_instance_count" {
  description = "Maximum number of API instances."
  type        = number
  default     = 2

  validation {
    condition     = var.max_instance_count >= 1
    error_message = "max_instance_count must be at least 1."
  }
}

variable "deletion_protection" {
  description = "Protect the Cloud Run service from accidental Terraform deletion."
  type        = bool
  default     = true
}

variable "log_level" {
  description = "Log level for the API service."
  type        = string
  default     = "INFO"

  validation {
    condition     = contains(["DEBUG", "INFO", "WARN", "ERROR"], var.log_level)
    error_message = "log_level must be one of DEBUG, INFO, WARN, or ERROR."
  }
}

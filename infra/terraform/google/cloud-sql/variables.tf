variable "project_id" {
  description = "Google Cloud project that owns the Cloud SQL instance."
  type        = string
}

variable "region" {
  description = "Region for the Cloud SQL instance."
  type        = string
  default     = "australia-southeast1"
}

variable "terraform_state_bucket" {
  description = "GCS bucket containing the private-networking Terraform state read by this root."
  type        = string
}

variable "private_networking_state_prefix" {
  description = "GCS prefix of the private-networking Terraform state."
  type        = string
  default     = "google/private-networking"
}

variable "instance_name" {
  description = "Cloud SQL instance name."
  type        = string
  default     = "phrasely"
}

variable "database_name" {
  description = "Application database created on the instance."
  type        = string
  default     = "phrasely"
}

variable "database_version" {
  description = "Cloud SQL PostgreSQL major version. Keep this aligned with the Railway source."
  type        = string
  default     = "POSTGRES_18"

  validation {
    condition     = var.database_version == "POSTGRES_18"
    error_message = "database_version must remain POSTGRES_18 while Railway production runs PostgreSQL 18."
  }
}

variable "edition" {
  description = "Cloud SQL edition. Enterprise supports the low-cost shared-core tier used by Phrasely."
  type        = string
  default     = "ENTERPRISE"

  validation {
    condition     = var.edition == "ENTERPRISE"
    error_message = "edition must be ENTERPRISE; Enterprise Plus is disproportionate for the current workload."
  }
}

variable "tier" {
  description = "Cloud SQL machine tier. Increase this later if monitoring shows sustained resource pressure."
  type        = string
  default     = "db-g1-small"
}

variable "availability_type" {
  description = "ZONAL keeps initial cost proportional; change to REGIONAL when HA is justified."
  type        = string
  default     = "ZONAL"

  validation {
    condition     = contains(["ZONAL", "REGIONAL"], var.availability_type)
    error_message = "availability_type must be ZONAL or REGIONAL."
  }
}

variable "disk_size_gb" {
  description = "Initial SSD capacity. Automatic growth is enabled separately."
  type        = number
  default     = 10

  validation {
    condition     = var.disk_size_gb >= 10
    error_message = "disk_size_gb must be at least 10."
  }
}

variable "backup_start_time" {
  description = "Daily backup start time in UTC, formatted HH:MM."
  type        = string
  default     = "16:00"

  validation {
    condition     = can(regex("^(?:[01][0-9]|2[0-3]):[0-5][0-9]$", var.backup_start_time))
    error_message = "backup_start_time must use 24-hour HH:MM format."
  }
}

variable "maintenance_window_day" {
  description = "Weekly maintenance day, where 1 is Monday and 7 is Sunday."
  type        = number
  default     = 7

  validation {
    condition     = var.maintenance_window_day >= 1 && var.maintenance_window_day <= 7
    error_message = "maintenance_window_day must be between 1 and 7."
  }
}

variable "maintenance_window_hour" {
  description = "Maintenance-window start hour in UTC."
  type        = number
  default     = 16

  validation {
    condition     = var.maintenance_window_hour >= 0 && var.maintenance_window_hour <= 23
    error_message = "maintenance_window_hour must be between 0 and 23."
  }
}

variable "deletion_protection" {
  description = "Protect the instance at both the Terraform and Cloud SQL API layers."
  type        = bool
  default     = true
}

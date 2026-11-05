variable "organization_id" {
  description = "Numeric Google Cloud organization ID."
  type        = string
}

variable "provider_project_id" {
  description = "Existing project used for Google provider requests."
  type        = string
}

variable "region" {
  description = "Default Google Cloud region."
  type        = string
}

variable "folders" {
  description = "Folders managed directly below the organization."
  type = map(object({
    display_name = string
  }))
}

variable "projects" {
  description = "Projects managed by this foundation and their destination folder keys."
  type = map(object({
    project_id      = string
    name            = string
    folder_key      = string
    billing_account = string
    import_existing = optional(bool, false)
  }))

  validation {
    condition = alltrue([
      for project in values(var.projects) : contains(keys(var.folders), project.folder_key)
    ])
    error_message = "Every project.folder_key must reference a key in folders."
  }
}

data "google_organization" "phrasely" {
  organization = var.organization_id
}

resource "google_folder" "environment" {
  for_each = var.folders

  display_name        = each.value.display_name
  parent              = data.google_organization.phrasely.name
  deletion_protection = true
  deletion_policy     = "PREVENT"
}

resource "google_project" "environment" {
  for_each = var.projects

  project_id      = each.value.project_id
  name            = each.value.name
  folder_id       = google_folder.environment[each.value.folder_key].name
  billing_account = each.value.billing_account
  deletion_policy = "PREVENT"

  lifecycle {
    prevent_destroy = true
  }
}

locals {
  imported_projects = {
    for key, project in var.projects : key => project
    if project.import_existing
  }
}

import {
  for_each = local.imported_projects

  to = google_project.environment[each.key]
  id = each.value.project_id
}

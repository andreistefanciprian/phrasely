output "folders" {
  description = "Managed folder resource names keyed by configuration name."
  value = {
    for key, folder in google_folder.environment : key => folder.name
  }
}

output "projects" {
  description = "Managed project IDs keyed by configuration name."
  value = {
    for key, project in google_project.environment : key => project.project_id
  }
}

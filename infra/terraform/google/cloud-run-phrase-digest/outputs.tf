output "job_name" {
  description = "Cloud Run job name used by the deployment workflow."
  value       = google_cloud_run_v2_job.phrase_digest.name
}

output "runtime_service_account" {
  description = "Identity used by Phrase Digest job executions."
  value       = google_service_account.phrase_digest_runtime.email
}

output "scheduler_service_account" {
  description = "Identity used by Cloud Scheduler to execute the job."
  value       = google_service_account.phrase_digest_scheduler.email
}

output "scheduler_name" {
  description = "Paused Cloud Scheduler trigger name."
  value       = google_cloud_scheduler_job.phrase_digest.name
}

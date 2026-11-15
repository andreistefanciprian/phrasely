output "instance_name" {
  description = "Cloud SQL instance name."
  value       = google_sql_database_instance.postgres.name
}

output "connection_name" {
  description = "Cloud SQL connection name used by connectors and administrative tooling."
  value       = google_sql_database_instance.postgres.connection_name
}

output "private_ip_address" {
  description = "Private database address reachable only through the application VPC."
  value       = google_sql_database_instance.postgres.private_ip_address
}

output "database_name" {
  description = "Application database name."
  value       = google_sql_database.phrasely.name
}

output "database_port" {
  description = "PostgreSQL port."
  value       = 5432
}

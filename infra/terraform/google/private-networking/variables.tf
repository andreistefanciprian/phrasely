variable "project_id" {
  description = "Google Cloud project that owns the private network."
  type        = string
}

variable "region" {
  description = "Region used by the application and load-balancer proxy subnets."
  type        = string
}

variable "network_name" {
  description = "Name of the application VPC."
  type        = string
  default     = "phrasely"
}

variable "application_subnetwork_name" {
  description = "Name of the subnet used by Cloud Run Direct VPC egress."
  type        = string
  default     = "phrasely-app"
}

variable "application_subnetwork_cidr" {
  description = "Primary IPv4 range for Cloud Run Direct VPC egress."
  type        = string
  default     = "10.10.0.0/24"
}

variable "proxy_subnetwork_name" {
  description = "Name of the proxy-only subnet used by the regional internal Application Load Balancer."
  type        = string
  default     = "phrasely-proxy"
}

variable "proxy_subnetwork_cidr" {
  description = "IPv4 range reserved for regional managed load-balancer proxies."
  type        = string
  default     = "10.10.1.0/24"
}

variable "private_services_range_name" {
  description = "Name of the reserved VPC peering range used by managed services such as Cloud SQL."
  type        = string
  default     = "phrasely-private-services"
}

variable "private_services_prefix_length" {
  description = "Prefix length of the automatically allocated private-services range."
  type        = number
  default     = 16

  validation {
    condition     = var.private_services_prefix_length >= 16 && var.private_services_prefix_length <= 24
    error_message = "private_services_prefix_length must be between 16 and 24."
  }
}

variable "private_dns_domain" {
  description = "Private DNS suffix, including its trailing dot. Cloudflare remains authoritative for the public parent zone."
  type        = string
  default     = "internal.getphrasely.com."

  validation {
    condition     = endswith(var.private_dns_domain, ".")
    error_message = "private_dns_domain must end with a dot."
  }
}

variable "private_dns_zone_name" {
  description = "Google Cloud DNS managed-zone name."
  type        = string
  default     = "internal-getphrasely-com"
}

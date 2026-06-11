variable "subscription_id" {
  type        = string
  description = "Azure subscription ID to deploy into."
}

variable "location" {
  type    = string
  default = "eastus"
}

variable "db_admin_password" {
  type        = string
  sensitive   = true
  description = "PostgreSQL administrator password (set via TF_VAR_db_admin_password)."
}

variable "jwt_secret" {
  type        = string
  sensitive   = true
  description = "JWT signing secret (set via TF_VAR_jwt_secret)."
}

variable "image_tag" {
  type        = string
  description = "Container image tag to deploy (required for prod — a specific git SHA)."
}

variable "enable_ai" {
  type    = bool
  default = true
}

variable "alert_email" {
  type        = string
  default     = ""
  description = "Ops email for monitoring alerts (set via TF_VAR_alert_email)."
}

variable "acs_connection_string" {
  type        = string
  default     = ""
  sensitive   = true
  description = "Azure Communication Services connection string for email (TF_VAR_acs_connection_string). Empty = dev log sender."
}

variable "email_from_address" {
  type        = string
  default     = ""
  description = "Verified ACS sender address, e.g. DoNotReply@yourdomain.com."
}

variable "frontend_origins" {
  type = list(string)
  # Not wildcarded in prod: blob CORS should only allow the real web origin so
  # browsers from other sites can't drive direct-to-blob uploads/downloads.
  # Override via TF_VAR_frontend_origins with your actual domain(s).
  default     = ["https://app.beaverdam.com"]
  description = "Allowed CORS origins for blob storage (the production web URL)."

  validation {
    condition     = !contains(var.frontend_origins, "*")
    error_message = "Do not use \"*\" for production blob CORS; list the real web origin(s)."
  }
}

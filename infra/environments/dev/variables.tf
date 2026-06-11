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
  default     = "latest"
  description = "Container image tag to deploy (usually the git SHA)."
}

variable "frontend_origins" {
  type    = list(string)
  default = ["*"]
}

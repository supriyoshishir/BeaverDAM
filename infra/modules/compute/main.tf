# Container Apps environment + API / Worker / Web apps.
#
# A user-assigned managed identity is used for both Key Vault secret resolution
# and is granted access here (before the apps exist), which avoids the
# create-order cycle you hit with system-assigned identities + KV references.
# Images are pulled from ACR using admin credentials (stored as an app secret).

variable "name_prefix" { type = string }
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "log_analytics_workspace_id" { type = string }
variable "infrastructure_subnet_id" { type = string }

variable "acr_login_server" { type = string }
variable "acr_admin_username" { type = string }
variable "acr_admin_password" {
  type      = string
  sensitive = true
}

variable "key_vault_id" { type = string }
variable "tenant_id" { type = string }
# name -> versionless KV secret id (from the keyvault module).
variable "kv_secret_ids" { type = map(string) }

variable "image_tag" {
  type    = string
  default = "latest"
}
variable "storage_account_name" { type = string }
variable "storage_container" {
  type    = string
  default = "assets"
}
variable "servicebus_subscription" {
  type    = string
  default = "worker"
}
variable "ai_use_mock" {
  type    = string
  default = "true"
}
variable "ai_vision_endpoint" {
  type    = string
  default = ""
}
variable "scan_mode" {
  type    = string
  default = "allow_all" # prod sets "defender"
}
variable "email_use_log" {
  type    = string
  default = "true" # prod sets "false" once ACS is configured
}
variable "email_from_address" {
  type    = string
  default = "" # verified ACS sender, e.g. DoNotReply@<domain>
}

# Replica bounds (prod overrides).
variable "api_min_replicas" { default = 1 }
variable "api_max_replicas" { default = 5 }
variable "worker_min_replicas" { default = 1 }
variable "worker_max_replicas" { default = 3 }
variable "web_min_replicas" { default = 1 }
variable "web_max_replicas" { default = 3 }

variable "tags" {
  type    = map(string)
  default = {}
}

locals {
  api_image     = "${var.acr_login_server}/beaverdam-api:${var.image_tag}"
  worker_image  = "${var.acr_login_server}/beaverdam-worker:${var.image_tag}"
  web_image     = "${var.acr_login_server}/beaverdam-web:${var.image_tag}"
  migrate_image = "${var.acr_login_server}/beaverdam-migrate:${var.image_tag}"
}

resource "azurerm_user_assigned_identity" "apps" {
  name                = "${var.name_prefix}-apps-id"
  location            = var.location
  resource_group_name = var.resource_group_name
  tags                = var.tags
}

# Grant the apps' identity read access to all secrets.
resource "azurerm_key_vault_access_policy" "apps" {
  key_vault_id       = var.key_vault_id
  tenant_id          = var.tenant_id
  object_id          = azurerm_user_assigned_identity.apps.principal_id
  secret_permissions = ["Get", "List"]
}

resource "azurerm_container_app_environment" "this" {
  name                       = "${var.name_prefix}-cae"
  location                   = var.location
  resource_group_name        = var.resource_group_name
  log_analytics_workspace_id = var.log_analytics_workspace_id
  infrastructure_subnet_id   = var.infrastructure_subnet_id
  tags                       = var.tags
}

# ── API ───────────────────────────────────────────────────────────────────────
resource "azurerm_container_app" "api" {
  name                         = "${var.name_prefix}-api"
  container_app_environment_id = azurerm_container_app_environment.this.id
  resource_group_name          = var.resource_group_name
  revision_mode                = "Single"
  tags                         = var.tags

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.apps.id]
  }

  registry {
    server               = var.acr_login_server
    username             = var.acr_admin_username
    password_secret_name = "acr-password"
  }

  secret {
    name  = "acr-password"
    value = var.acr_admin_password
  }
  secret {
    name                = "db-connection-string"
    key_vault_secret_id = var.kv_secret_ids["db-connection-string"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "jwt-secret"
    key_vault_secret_id = var.kv_secret_ids["jwt-secret"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "storage-account-key"
    key_vault_secret_id = var.kv_secret_ids["storage-account-key"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "servicebus-connection-string"
    key_vault_secret_id = var.kv_secret_ids["servicebus-connection-string"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  dynamic "secret" {
    for_each = contains(keys(var.kv_secret_ids), "acs-connection-string") ? [1] : []
    content {
      name                = "acs-connection-string"
      key_vault_secret_id = var.kv_secret_ids["acs-connection-string"]
      identity            = azurerm_user_assigned_identity.apps.id
    }
  }

  ingress {
    external_enabled = true
    target_port      = 8080
    transport        = "auto"
    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }

  template {
    min_replicas = var.api_min_replicas
    max_replicas = var.api_max_replicas

    container {
      name   = "api"
      image  = local.api_image
      cpu    = 0.5
      memory = "1Gi"

      env {
        name  = "PORT"
        value = "8080"
      }
      env {
        name        = "DATABASE_URL"
        secret_name = "db-connection-string"
      }
      env {
        name        = "JWT_SECRET"
        secret_name = "jwt-secret"
      }
      env {
        name  = "AZURE_STORAGE_ACCOUNT"
        value = var.storage_account_name
      }
      env {
        name        = "AZURE_STORAGE_KEY"
        secret_name = "storage-account-key"
      }
      env {
        name  = "AZURE_STORAGE_CONTAINER"
        value = var.storage_container
      }
      env {
        name  = "AZURE_STORAGE_EMULATOR"
        value = "false"
      }
      env {
        name        = "AZURE_SERVICE_BUS_CONNECTION_STRING"
        secret_name = "servicebus-connection-string"
      }
      env {
        name  = "SERVICE_BUS_SUBSCRIPTION"
        value = var.servicebus_subscription
      }
      env {
        name  = "APP_BASE_URL"
        value = "https://${azurerm_container_app.web.ingress[0].fqdn}"
      }
      env {
        name  = "EMAIL_USE_LOG"
        value = var.email_use_log
      }
      env {
        name  = "EMAIL_FROM_ADDRESS"
        value = var.email_from_address
      }
      dynamic "env" {
        for_each = contains(keys(var.kv_secret_ids), "acs-connection-string") ? [1] : []
        content {
          name        = "ACS_CONNECTION_STRING"
          secret_name = "acs-connection-string"
        }
      }
    }

    http_scale_rule {
      name                = "http-concurrency"
      concurrent_requests = "50"
    }
  }
}

# ── Worker ────────────────────────────────────────────────────────────────────
resource "azurerm_container_app" "worker" {
  name                         = "${var.name_prefix}-worker"
  container_app_environment_id = azurerm_container_app_environment.this.id
  resource_group_name          = var.resource_group_name
  revision_mode                = "Single"
  tags                         = var.tags

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.apps.id]
  }

  registry {
    server               = var.acr_login_server
    username             = var.acr_admin_username
    password_secret_name = "acr-password"
  }

  secret {
    name  = "acr-password"
    value = var.acr_admin_password
  }
  secret {
    name                = "db-connection-string"
    key_vault_secret_id = var.kv_secret_ids["db-connection-string"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "jwt-secret"
    key_vault_secret_id = var.kv_secret_ids["jwt-secret"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "storage-account-key"
    key_vault_secret_id = var.kv_secret_ids["storage-account-key"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  secret {
    name                = "servicebus-connection-string"
    key_vault_secret_id = var.kv_secret_ids["servicebus-connection-string"]
    identity            = azurerm_user_assigned_identity.apps.id
  }
  dynamic "secret" {
    for_each = contains(keys(var.kv_secret_ids), "ai-services-key") ? [1] : []
    content {
      name                = "ai-services-key"
      key_vault_secret_id = var.kv_secret_ids["ai-services-key"]
      identity            = azurerm_user_assigned_identity.apps.id
    }
  }

  template {
    min_replicas = var.worker_min_replicas
    max_replicas = var.worker_max_replicas

    container {
      name   = "worker"
      image  = local.worker_image
      cpu    = 1.0
      memory = "2Gi"

      env {
        name  = "WORKER_HEALTH_PORT"
        value = "8081"
      }
      env {
        name        = "DATABASE_URL"
        secret_name = "db-connection-string"
      }
      env {
        name        = "JWT_SECRET"
        secret_name = "jwt-secret"
      }
      env {
        name  = "AZURE_STORAGE_ACCOUNT"
        value = var.storage_account_name
      }
      env {
        name        = "AZURE_STORAGE_KEY"
        secret_name = "storage-account-key"
      }
      env {
        name  = "AZURE_STORAGE_CONTAINER"
        value = var.storage_container
      }
      env {
        name  = "AZURE_STORAGE_EMULATOR"
        value = "false"
      }
      env {
        name        = "AZURE_SERVICE_BUS_CONNECTION_STRING"
        secret_name = "servicebus-connection-string"
      }
      env {
        name  = "SERVICE_BUS_SUBSCRIPTION"
        value = var.servicebus_subscription
      }
      env {
        name  = "AI_USE_MOCK"
        value = var.ai_use_mock
      }
      env {
        name  = "AZURE_VISION_ENDPOINT"
        value = var.ai_vision_endpoint
      }
      env {
        name  = "SCAN_MODE"
        value = var.scan_mode
      }
      dynamic "env" {
        for_each = contains(keys(var.kv_secret_ids), "ai-services-key") ? [1] : []
        content {
          name        = "AZURE_VISION_KEY"
          secret_name = "ai-services-key"
        }
      }

      liveness_probe {
        transport = "HTTP"
        port      = 8081
        path      = "/healthz"
      }
    }

    # KEDA: scale on Service Bus subscription backlog for the upload topic.
    custom_scale_rule {
      name             = "servicebus-backlog"
      custom_rule_type = "azure-servicebus"
      metadata = {
        topicName        = "asset-uploaded"
        subscriptionName = var.servicebus_subscription
        messageCount     = "5"
      }
      authentication {
        secret_name       = "servicebus-connection-string"
        trigger_parameter = "connection"
      }
    }
  }
}

# ── Web (Next.js) ──────────────────────────────────────────────────────────────
resource "azurerm_container_app" "web" {
  name                         = "${var.name_prefix}-web"
  container_app_environment_id = azurerm_container_app_environment.this.id
  resource_group_name          = var.resource_group_name
  revision_mode                = "Single"
  tags                         = var.tags

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.apps.id]
  }

  registry {
    server               = var.acr_login_server
    username             = var.acr_admin_username
    password_secret_name = "acr-password"
  }
  secret {
    name  = "acr-password"
    value = var.acr_admin_password
  }

  ingress {
    external_enabled = true
    target_port      = 3000
    transport        = "auto"
    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }

  template {
    min_replicas = var.web_min_replicas
    max_replicas = var.web_max_replicas

    container {
      name   = "web"
      image  = local.web_image
      cpu    = 0.5
      memory = "1Gi"

      env {
        name  = "PORT"
        value = "3000"
      }
      env {
        name  = "HOSTNAME"
        value = "0.0.0.0"
      }
    }

    http_scale_rule {
      name                = "http-concurrency"
      concurrent_requests = "80"
    }
  }
}

# ── Migrations (one-shot job) ──────────────────────────────────────────────────
# golang-migrate CLI baked with the SQL files (api/Dockerfile.migrate). Runs
# inside the Container Apps environment so it can reach the private database.
# Start it from CI after each deploy: `az containerapp job start -n <name>`.
resource "azurerm_container_app_job" "migrate" {
  name                         = "${var.name_prefix}-migrate"
  location                     = var.location
  resource_group_name          = var.resource_group_name
  container_app_environment_id = azurerm_container_app_environment.this.id

  replica_timeout_in_seconds = 600
  replica_retry_limit        = 1

  manual_trigger_config {
    parallelism              = 1
    replica_completion_count = 1
  }

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.apps.id]
  }

  registry {
    server               = var.acr_login_server
    username             = var.acr_admin_username
    password_secret_name = "acr-password"
  }

  secret {
    name  = "acr-password"
    value = var.acr_admin_password
  }
  secret {
    name                = "db-connection-string"
    key_vault_secret_id = var.kv_secret_ids["db-connection-string"]
    identity            = azurerm_user_assigned_identity.apps.id
  }

  template {
    container {
      name   = "migrate"
      image  = local.migrate_image
      cpu    = 0.5
      memory = "1Gi"

      # The migrate/migrate image is alpine-based; use a shell so $DATABASE_URL
      # (sourced from the Key Vault secret) is expanded at runtime.
      command = ["/bin/sh", "-c"]
      args    = ["migrate -path /migrations -database \"$DATABASE_URL\" up"]

      env {
        name        = "DATABASE_URL"
        secret_name = "db-connection-string"
      }
    }
  }

  tags = var.tags
}

output "migrate_job_name" { value = azurerm_container_app_job.migrate.name }
output "api_url" { value = "https://${azurerm_container_app.api.ingress[0].fqdn}" }
output "web_url" { value = "https://${azurerm_container_app.web.ingress[0].fqdn}" }
output "apps_identity_id" { value = azurerm_user_assigned_identity.apps.id }
output "container_app_environment_name" { value = azurerm_container_app_environment.this.name }
output "api_app_name" { value = azurerm_container_app.api.name }
output "worker_app_name" { value = azurerm_container_app.worker.name }
output "web_app_name" { value = azurerm_container_app.web.name }

terraform {
  required_version = ">= 1.7"
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.110"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
  backend "azurerm" {}
}

provider "azurerm" {
  features {}
  subscription_id = var.subscription_id
}

data "azurerm_client_config" "current" {}

resource "random_string" "suffix" {
  length  = 6
  upper   = false
  special = false
}

locals {
  name_prefix = "beaverdam-prod"
  compact     = "beaverdamprod"
  tags = {
    project     = "beaverdam"
    environment = "prod"
    managed_by  = "terraform"
  }
}

resource "azurerm_resource_group" "this" {
  name     = "${local.name_prefix}-rg"
  location = var.location
  tags     = local.tags
}

module "networking" {
  source              = "../../modules/networking"
  name_prefix         = local.name_prefix
  location            = var.location
  resource_group_name = azurerm_resource_group.this.name
  tags                = local.tags
}

module "monitoring" {
  source              = "../../modules/monitoring"
  name_prefix         = local.name_prefix
  location            = var.location
  resource_group_name = azurerm_resource_group.this.name
  retention_in_days   = 90
  enable_alerts       = true
  alert_email         = var.alert_email
  tags                = local.tags
}

module "registry" {
  source              = "../../modules/registry"
  name                = "${local.compact}acr${random_string.suffix.result}"
  location            = var.location
  resource_group_name = azurerm_resource_group.this.name
  sku                 = "Standard"
  tags                = local.tags
}

module "database" {
  source                       = "../../modules/database"
  name_prefix                  = local.name_prefix
  location                     = var.location
  resource_group_name          = azurerm_resource_group.this.name
  delegated_subnet_id          = module.networking.database_subnet_id
  private_dns_zone_id          = module.networking.postgres_dns_zone_id
  administrator_password       = var.db_admin_password
  sku_name                     = "GP_Standard_D2ds_v5"
  storage_mb                   = 131072
  max_connections              = "200"
  backup_retention_days        = 35
  geo_redundant_backup_enabled = true
  tags                         = local.tags
}

module "storage" {
  source                          = "../../modules/storage"
  name                            = "${local.compact}st${random_string.suffix.result}"
  location                        = var.location
  resource_group_name             = azurerm_resource_group.this.name
  account_replication_type        = "GRS"
  frontend_origins                = var.frontend_origins
  privatelink_subnet_id           = module.networking.privatelink_subnet_id
  blob_dns_zone_id                = module.networking.blob_dns_zone_id
  enable_private_endpoint         = true
  enable_defender                 = true # prod: on-upload malware scanning
  scan_result_servicebus_topic_id = module.messaging.scan_result_topic_id
  servicebus_namespace_id         = module.messaging.namespace_id
  tags                            = local.tags
}

module "messaging" {
  source                  = "../../modules/messaging"
  name                    = "${local.name_prefix}-sb-${random_string.suffix.result}"
  location                = var.location
  resource_group_name     = azurerm_resource_group.this.name
  sku                     = "Standard"
  privatelink_subnet_id   = module.networking.privatelink_subnet_id
  servicebus_dns_zone_id  = module.networking.servicebus_dns_zone_id
  enable_private_endpoint = true
  tags                    = local.tags
}

module "ai" {
  count               = var.enable_ai ? 1 : 0
  source              = "../../modules/ai"
  name                = "${local.compact}vision${random_string.suffix.result}"
  location            = var.location
  resource_group_name = azurerm_resource_group.this.name
  sku_name            = "S1"
  tags                = local.tags
}

module "keyvault" {
  source              = "../../modules/keyvault"
  name                = "${local.name_prefix}-kv-${random_string.suffix.result}"
  location            = var.location
  resource_group_name = azurerm_resource_group.this.name
  tenant_id           = data.azurerm_client_config.current.tenant_id
  deployer_object_id  = data.azurerm_client_config.current.object_id
  secrets = {
    "db-connection-string"         = module.database.connection_string
    "jwt-secret"                   = var.jwt_secret
    "storage-account-key"          = module.storage.primary_access_key
    "servicebus-connection-string" = module.messaging.connection_string
    "ai-services-key"              = var.enable_ai ? module.ai[0].key : ""
    # Skipped automatically when empty (keyvault module filters blank values).
    "acs-connection-string" = var.acs_connection_string
  }
  tags = local.tags
}

module "compute" {
  source                     = "../../modules/compute"
  name_prefix                = local.name_prefix
  location                   = var.location
  resource_group_name        = azurerm_resource_group.this.name
  log_analytics_workspace_id = module.monitoring.log_analytics_workspace_id
  infrastructure_subnet_id   = module.networking.containerapps_subnet_id

  acr_login_server   = module.registry.login_server
  acr_admin_username = module.registry.admin_username
  acr_admin_password = module.registry.admin_password

  key_vault_id  = module.keyvault.vault_id
  tenant_id     = data.azurerm_client_config.current.tenant_id
  kv_secret_ids = module.keyvault.secret_ids

  image_tag               = var.image_tag
  storage_account_name    = module.storage.account_name
  storage_container       = module.storage.container_name
  servicebus_subscription = module.messaging.subscription_name
  ai_use_mock             = var.enable_ai ? "false" : "true"
  ai_vision_endpoint      = var.enable_ai ? module.ai[0].endpoint : ""
  scan_mode               = "defender"
  email_use_log           = "false"
  email_from_address      = var.email_from_address

  api_min_replicas    = 2
  api_max_replicas    = 10
  worker_min_replicas = 2
  worker_max_replicas = 6
  web_min_replicas    = 2
  web_max_replicas    = 6

  tags = local.tags
}

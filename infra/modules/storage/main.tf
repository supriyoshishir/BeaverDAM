# Azure Storage Account for asset blobs (private endpoint + soft delete + versioning).

variable "name" { type = string } # globally unique, 3-24 lowercase alnum
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "account_replication_type" {
  type    = string
  default = "LRS" # dev; prod overrides to GRS
}
variable "container_name" {
  type    = string
  default = "assets"
}
variable "frontend_origins" {
  type    = list(string)
  default = ["*"]
}
variable "privatelink_subnet_id" { type = string }
variable "blob_dns_zone_id" { type = string }
variable "enable_private_endpoint" {
  type    = bool
  default = true
}
variable "enable_defender" {
  type    = bool
  default = false # prod enables Defender for Storage malware scanning
}
variable "malware_scan_cap_gb" {
  type    = number
  default = 5000 # monthly on-upload scanning cap (GB)
}
variable "scan_result_servicebus_topic_id" {
  type    = string
  default = "" # Service Bus topic that malware verdicts are routed to
}
variable "servicebus_namespace_id" {
  type    = string
  default = "" # for granting Event Grid the Service Bus Data Sender role
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_storage_account" "this" {
  name                            = var.name
  location                        = var.location
  resource_group_name             = var.resource_group_name
  account_tier                    = "Standard"
  account_kind                    = "StorageV2"
  account_replication_type        = var.account_replication_type
  min_tls_version                 = "TLS1_2"
  allow_nested_items_to_be_public = false
  tags                            = var.tags

  blob_properties {
    versioning_enabled = true
    delete_retention_policy {
      days = 30
    }
    container_delete_retention_policy {
      days = 30
    }
    cors_rule {
      allowed_origins    = var.frontend_origins
      allowed_methods    = ["GET", "PUT", "POST", "HEAD", "OPTIONS"]
      allowed_headers    = ["*"]
      exposed_headers    = ["*"]
      max_age_in_seconds = 3600
    }
  }
}

resource "azurerm_storage_container" "assets" {
  name                  = var.container_name
  storage_account_name  = azurerm_storage_account.this.name
  container_access_type = "private"
}

resource "azurerm_private_endpoint" "blob" {
  count               = var.enable_private_endpoint ? 1 : 0
  name                = "${var.name}-blob-pe"
  location            = var.location
  resource_group_name = var.resource_group_name
  subnet_id           = var.privatelink_subnet_id
  tags                = var.tags

  private_service_connection {
    name                           = "${var.name}-blob-psc"
    private_connection_resource_id = azurerm_storage_account.this.id
    subresource_names              = ["blob"]
    is_manual_connection           = false
  }

  private_dns_zone_group {
    name                 = "blob"
    private_dns_zone_ids = [var.blob_dns_zone_id]
  }
}

# ── Microsoft Defender for Storage: on-upload malware scanning ────────────────
# Defender scans every uploaded blob and emits a Microsoft.Security.
# MalwareScanningResult event. An Event Grid system topic on the account routes
# those events to the Service Bus topic the worker consumes (worker.HandleScanResult),
# which quarantines malicious assets.
resource "azurerm_security_center_storage_defender" "this" {
  count                                       = var.enable_defender ? 1 : 0
  storage_account_id                          = azurerm_storage_account.this.id
  malware_scanning_on_upload_enabled          = true
  malware_scanning_on_upload_cap_gb_per_month = var.malware_scan_cap_gb
  override_subscription_settings_enabled      = true
}

resource "azurerm_eventgrid_system_topic" "malware" {
  count                  = var.enable_defender ? 1 : 0
  name                   = "${var.name}-malware-egst"
  location               = var.location
  resource_group_name    = var.resource_group_name
  source_arm_resource_id = azurerm_storage_account.this.id
  topic_type             = "Microsoft.Storage.StorageAccounts"
  tags                   = var.tags

  identity {
    type = "SystemAssigned"
  }
}

# Event Grid delivers to the Service Bus topic using the system topic's managed
# identity, which must hold the Service Bus Data Sender role on the namespace.
resource "azurerm_role_assignment" "eventgrid_sb_sender" {
  count                = var.enable_defender ? 1 : 0
  scope                = var.servicebus_namespace_id
  role_definition_name = "Azure Service Bus Data Sender"
  principal_id         = azurerm_eventgrid_system_topic.malware[0].identity[0].principal_id
}

resource "azurerm_eventgrid_system_topic_event_subscription" "malware" {
  count                         = var.enable_defender ? 1 : 0
  name                          = "malware-to-servicebus"
  system_topic                  = azurerm_eventgrid_system_topic.malware[0].name
  resource_group_name           = var.resource_group_name
  included_event_types          = ["Microsoft.Security.MalwareScanningResult"]
  service_bus_topic_endpoint_id = var.scan_result_servicebus_topic_id

  delivery_identity {
    type = "SystemAssigned"
  }

  depends_on = [azurerm_role_assignment.eventgrid_sb_sender]
}

output "account_name" { value = azurerm_storage_account.this.name }
output "container_name" { value = azurerm_storage_container.assets.name }
output "primary_access_key" {
  value     = azurerm_storage_account.this.primary_access_key
  sensitive = true
}
output "connection_string" {
  value     = azurerm_storage_account.this.primary_connection_string
  sensitive = true
}
output "blob_endpoint" { value = azurerm_storage_account.this.primary_blob_endpoint }

# Azure Database for PostgreSQL Flexible Server (private VNet access).

variable "name_prefix" { type = string }
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "delegated_subnet_id" { type = string }
variable "private_dns_zone_id" { type = string }
variable "administrator_login" {
  type    = string
  default = "beaverdam"
}
variable "administrator_password" {
  type      = string
  sensitive = true
}
variable "database_name" {
  type    = string
  default = "beaverdam"
}
variable "sku_name" {
  type    = string
  default = "B_Standard_B1ms" # dev; prod overrides to GP_Standard_D2ds_v5 etc.
}
variable "storage_mb" {
  type    = number
  default = 32768
}
variable "postgres_version" {
  type    = string
  default = "16"
}
variable "max_connections" {
  type    = string
  default = "100"
}
variable "backup_retention_days" {
  type    = number
  default = 7 # prod overrides to 35 (max for automated PITR backups)
}
variable "geo_redundant_backup_enabled" {
  type    = bool
  default = false # prod enables cross-region backup redundancy
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_postgresql_flexible_server" "this" {
  name                          = "${var.name_prefix}-pg"
  location                      = var.location
  resource_group_name           = var.resource_group_name
  version                       = var.postgres_version
  administrator_login           = var.administrator_login
  administrator_password        = var.administrator_password
  sku_name                      = var.sku_name
  storage_mb                    = var.storage_mb
  delegated_subnet_id           = var.delegated_subnet_id
  private_dns_zone_id           = var.private_dns_zone_id
  public_network_access_enabled = false
  zone                          = "1"
  backup_retention_days         = var.backup_retention_days
  geo_redundant_backup_enabled  = var.geo_redundant_backup_enabled
  tags                          = var.tags
}

resource "azurerm_postgresql_flexible_server_database" "this" {
  name      = var.database_name
  server_id = azurerm_postgresql_flexible_server.this.id
  charset   = "UTF8"
  collation = "en_US.utf8"
}

# Row-Level Security is enforced per-table in migration 000012; no server flag is
# required. We do raise max_connections to suit the Container Apps pool sizes.
resource "azurerm_postgresql_flexible_server_configuration" "max_connections" {
  name      = "max_connections"
  server_id = azurerm_postgresql_flexible_server.this.id
  value     = var.max_connections
}

locals {
  hostname = azurerm_postgresql_flexible_server.this.fqdn
  connection_string = format(
    "postgres://%s:%s@%s:5432/%s?sslmode=require",
    var.administrator_login,
    var.administrator_password,
    azurerm_postgresql_flexible_server.this.fqdn,
    var.database_name,
  )
}

output "hostname" { value = local.hostname }
output "database_name" { value = var.database_name }
output "connection_string" {
  value     = local.connection_string
  sensitive = true
}

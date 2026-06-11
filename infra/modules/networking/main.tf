# Networking: VNet + subnets + private DNS zones.
# Other modules create their own private endpoints using the subnet/zone IDs
# exported here (avoids a dependency cycle).

variable "name_prefix" { type = string }
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "address_space" {
  type    = list(string)
  default = ["10.20.0.0/16"]
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_virtual_network" "this" {
  name                = "${var.name_prefix}-vnet"
  location            = var.location
  resource_group_name = var.resource_group_name
  address_space       = var.address_space
  tags                = var.tags
}

# Container Apps environment subnet (delegated, /23 minimum).
resource "azurerm_subnet" "containerapps" {
  name                 = "snet-containerapps"
  resource_group_name  = var.resource_group_name
  virtual_network_name = azurerm_virtual_network.this.name
  address_prefixes     = [cidrsubnet(var.address_space[0], 7, 0)] # 10.20.0.0/23

  delegation {
    name = "containerapps"
    service_delegation {
      name    = "Microsoft.App/environments"
      actions = ["Microsoft.Network/virtualNetworks/subnets/join/action"]
    }
  }
}

# PostgreSQL Flexible Server delegated subnet (VNet integration / private access).
resource "azurerm_subnet" "database" {
  name                 = "snet-database"
  resource_group_name  = var.resource_group_name
  virtual_network_name = azurerm_virtual_network.this.name
  address_prefixes     = [cidrsubnet(var.address_space[0], 8, 4)] # 10.20.2.0/24

  delegation {
    name = "postgres"
    service_delegation {
      name    = "Microsoft.DBforPostgreSQL/flexibleServers"
      actions = ["Microsoft.Network/virtualNetworks/subnets/join/action"]
    }
  }
}

# Private endpoints subnet (Storage, Service Bus).
resource "azurerm_subnet" "privatelink" {
  name                              = "snet-privatelink"
  resource_group_name               = var.resource_group_name
  virtual_network_name              = azurerm_virtual_network.this.name
  address_prefixes                  = [cidrsubnet(var.address_space[0], 8, 5)] # 10.20.3.0/24
  private_endpoint_network_policies = "Disabled"
}

# ── Private DNS zones ─────────────────────────────────────────────────────────

locals {
  dns_zones = {
    blob       = "privatelink.blob.core.windows.net"
    servicebus = "privatelink.servicebus.windows.net"
    postgres   = "privatelink.postgres.database.azure.com"
  }
}

resource "azurerm_private_dns_zone" "this" {
  for_each            = local.dns_zones
  name                = each.value
  resource_group_name = var.resource_group_name
  tags                = var.tags
}

resource "azurerm_private_dns_zone_virtual_network_link" "this" {
  for_each              = local.dns_zones
  name                  = "${each.key}-link"
  resource_group_name   = var.resource_group_name
  private_dns_zone_name = azurerm_private_dns_zone.this[each.key].name
  virtual_network_id    = azurerm_virtual_network.this.id
  registration_enabled  = false
  tags                  = var.tags
}

# ── Outputs ───────────────────────────────────────────────────────────────────

output "vnet_id" { value = azurerm_virtual_network.this.id }
output "containerapps_subnet_id" { value = azurerm_subnet.containerapps.id }
output "database_subnet_id" { value = azurerm_subnet.database.id }
output "privatelink_subnet_id" { value = azurerm_subnet.privatelink.id }

output "blob_dns_zone_id" { value = azurerm_private_dns_zone.this["blob"].id }
output "servicebus_dns_zone_id" { value = azurerm_private_dns_zone.this["servicebus"].id }
output "postgres_dns_zone_id" { value = azurerm_private_dns_zone.this["postgres"].id }

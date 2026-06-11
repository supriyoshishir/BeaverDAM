# Azure Container Registry. Admin user is enabled so Container Apps can pull
# images with registry credentials (stored as Container App secrets).

variable "name" { type = string } # globally unique, alnum only
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "sku" {
  type    = string
  default = "Basic" # dev; prod overrides to Standard
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_container_registry" "this" {
  name                = var.name
  location            = var.location
  resource_group_name = var.resource_group_name
  sku                 = var.sku
  admin_enabled       = true
  tags                = var.tags
}

output "login_server" { value = azurerm_container_registry.this.login_server }
output "admin_username" { value = azurerm_container_registry.this.admin_username }
output "admin_password" {
  value     = azurerm_container_registry.this.admin_password
  sensitive = true
}
output "id" { value = azurerm_container_registry.this.id }

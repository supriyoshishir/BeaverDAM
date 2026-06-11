# Azure AI Services (Computer Vision) for the worker's AI tagging step.
# Optional: dev typically runs with AI_USE_MOCK=true and skips this module.

variable "name" { type = string } # globally unique
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "sku_name" {
  type    = string
  default = "S1"
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_cognitive_account" "vision" {
  name                = var.name
  location            = var.location
  resource_group_name = var.resource_group_name
  kind                = "ComputerVision"
  sku_name            = var.sku_name
  tags                = var.tags
}

output "endpoint" { value = azurerm_cognitive_account.vision.endpoint }
output "key" {
  value     = azurerm_cognitive_account.vision.primary_access_key
  sensitive = true
}

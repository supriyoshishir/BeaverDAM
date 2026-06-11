# Azure Key Vault holding all service secrets. Container App managed identities
# are granted access in the compute module (which owns those identities), so this
# module only grants the Terraform deployer permission to write the secrets.

variable "name" { type = string } # globally unique, 3-24 alnum + hyphen
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "tenant_id" { type = string }
variable "deployer_object_id" { type = string } # object id running terraform apply
variable "secrets" {
  type      = map(string)
  sensitive = true
  default   = {}
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_key_vault" "this" {
  name                       = var.name
  location                   = var.location
  resource_group_name        = var.resource_group_name
  tenant_id                  = var.tenant_id
  sku_name                   = "standard"
  purge_protection_enabled   = false
  soft_delete_retention_days = 7

  # Allow the deployer (CI service principal) to manage secrets.
  access_policy {
    tenant_id          = var.tenant_id
    object_id          = var.deployer_object_id
    secret_permissions = ["Get", "List", "Set", "Delete", "Purge", "Recover"]
  }

  tags = var.tags
}

# Skip empty values (e.g. AI key when running with the mock vision service).
# for_each must use non-sensitive keys: iterate over the secret *names* (not
# sensitive) and read each value via sensitive map indexing so values are never
# exposed as a resource instance key or in plan output.
resource "azurerm_key_vault_secret" "this" {
  for_each     = nonsensitive(toset([for k, v in var.secrets : k if v != ""]))
  name         = each.key
  value        = var.secrets[each.key]
  key_vault_id = azurerm_key_vault.this.id
}

output "vault_id" { value = azurerm_key_vault.this.id }
output "vault_uri" { value = azurerm_key_vault.this.vault_uri }

# name -> versionless secret id, for Container App `key_vault_secret_id` refs.
output "secret_ids" {
  value = { for k, s in azurerm_key_vault_secret.this : k => s.versionless_id }
}

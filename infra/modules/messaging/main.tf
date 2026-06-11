# Azure Service Bus.
#
# NOTE — topics, not queues: the Go worker subscribes via
# NewReceiverForSubscription(topic, subscription) and publishes with
# NewSender(topic), so the application uses TOPICS + SUBSCRIPTIONS, not queues.
# Topics require the Standard SKU (Basic supports queues only). The prompt asked
# for Basic/dev + queues, but that is incompatible with the running code, so this
# module provisions topics on Standard. For a cheap dev setup, leave
# AZURE_SERVICE_BUS_CONNECTION_STRING empty so the app uses its in-process queue.
# Dead-lettering is built in to each subscription (a $DeadLetterQueue sub-queue).

variable "name" { type = string } # globally unique
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "sku" {
  type    = string
  default = "Standard"
}
variable "subscription_name" {
  type    = string
  default = "worker"
}
variable "max_delivery_count" {
  type    = number
  default = 3 # matches queue.MaxDeliveryAttempts
}
variable "privatelink_subnet_id" { type = string }
variable "servicebus_dns_zone_id" { type = string }
variable "enable_private_endpoint" {
  type    = bool
  default = false # Basic has no PE; only enable on Standard/Premium prod
}
variable "tags" {
  type    = map(string)
  default = {}
}

locals {
  # asset-scan-result receives Defender for Storage malware verdicts (routed in
  # via an Event Grid subscription); the worker consumes it like any other topic.
  topics = ["asset-uploaded", "asset-transcode", "workflow-step-completed", "asset-scan-result"]
}

resource "azurerm_servicebus_namespace" "this" {
  name                = var.name
  location            = var.location
  resource_group_name = var.resource_group_name
  sku                 = var.sku
  tags                = var.tags
}

resource "azurerm_servicebus_topic" "this" {
  for_each     = toset(local.topics)
  name         = each.value
  namespace_id = azurerm_servicebus_namespace.this.id
}

resource "azurerm_servicebus_subscription" "worker" {
  for_each                             = azurerm_servicebus_topic.this
  name                                 = var.subscription_name
  topic_id                             = each.value.id
  max_delivery_count                   = var.max_delivery_count
  dead_lettering_on_message_expiration = true
}

resource "azurerm_private_endpoint" "sb" {
  count               = var.enable_private_endpoint ? 1 : 0
  name                = "${var.name}-sb-pe"
  location            = var.location
  resource_group_name = var.resource_group_name
  subnet_id           = var.privatelink_subnet_id
  tags                = var.tags

  private_service_connection {
    name                           = "${var.name}-sb-psc"
    private_connection_resource_id = azurerm_servicebus_namespace.this.id
    subresource_names              = ["namespace"]
    is_manual_connection           = false
  }

  private_dns_zone_group {
    name                 = "servicebus"
    private_dns_zone_ids = [var.servicebus_dns_zone_id]
  }
}

output "connection_string" {
  value     = azurerm_servicebus_namespace.this.default_primary_connection_string
  sensitive = true
}
output "namespace_id" { value = azurerm_servicebus_namespace.this.id }
output "namespace_name" { value = azurerm_servicebus_namespace.this.name }
output "subscription_name" { value = var.subscription_name }
output "topic_names" { value = local.topics }

# Service Bus topic that Event Grid delivers Defender malware verdicts to.
output "scan_result_topic_id" {
  value = azurerm_servicebus_topic.this["asset-scan-result"].id
}

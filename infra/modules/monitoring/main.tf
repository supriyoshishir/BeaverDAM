# Log Analytics + Application Insights.

variable "name_prefix" { type = string }
variable "location" { type = string }
variable "resource_group_name" { type = string }
variable "retention_in_days" {
  type    = number
  default = 30
}
variable "alert_email" {
  type        = string
  default     = ""
  description = "Email address for alert notifications (no receiver if empty)."
}
variable "enable_alerts" {
  type    = bool
  default = true
}
variable "tags" {
  type    = map(string)
  default = {}
}

resource "azurerm_log_analytics_workspace" "this" {
  name                = "${var.name_prefix}-law"
  location            = var.location
  resource_group_name = var.resource_group_name
  sku                 = "PerGB2018"
  retention_in_days   = var.retention_in_days
  tags                = var.tags
}

resource "azurerm_application_insights" "this" {
  name                = "${var.name_prefix}-appi"
  location            = var.location
  resource_group_name = var.resource_group_name
  workspace_id        = azurerm_log_analytics_workspace.this.id
  application_type    = "web"
  tags                = var.tags
}

# ── Alerting ──────────────────────────────────────────────────────────────────
# An action group routes alerts to ops (email). Metric alerts watch the API's
# Application Insights signals: failed requests, server exceptions, and latency.
resource "azurerm_monitor_action_group" "this" {
  count               = var.enable_alerts ? 1 : 0
  name                = "${var.name_prefix}-ag"
  resource_group_name = var.resource_group_name
  short_name          = "beaverdam"
  tags                = var.tags

  dynamic "email_receiver" {
    for_each = var.alert_email != "" ? [var.alert_email] : []
    content {
      name          = "ops-email"
      email_address = email_receiver.value
    }
  }
}

resource "azurerm_monitor_metric_alert" "failed_requests" {
  count               = var.enable_alerts ? 1 : 0
  name                = "${var.name_prefix}-failed-requests"
  resource_group_name = var.resource_group_name
  scopes              = [azurerm_application_insights.this.id]
  description         = "Elevated rate of failed HTTP requests."
  severity            = 2
  window_size         = "PT5M"
  frequency           = "PT5M"

  criteria {
    metric_namespace = "microsoft.insights/components"
    metric_name      = "requests/failed"
    aggregation      = "Total"
    operator         = "GreaterThan"
    threshold        = 10
  }

  action {
    action_group_id = azurerm_monitor_action_group.this[0].id
  }
  tags = var.tags
}

resource "azurerm_monitor_metric_alert" "exceptions" {
  count               = var.enable_alerts ? 1 : 0
  name                = "${var.name_prefix}-server-exceptions"
  resource_group_name = var.resource_group_name
  scopes              = [azurerm_application_insights.this.id]
  description         = "Elevated server exception count."
  severity            = 2
  window_size         = "PT5M"
  frequency           = "PT5M"

  criteria {
    metric_namespace = "microsoft.insights/components"
    metric_name      = "exceptions/server"
    aggregation      = "Total"
    operator         = "GreaterThan"
    threshold        = 10
  }

  action {
    action_group_id = azurerm_monitor_action_group.this[0].id
  }
  tags = var.tags
}

resource "azurerm_monitor_metric_alert" "latency" {
  count               = var.enable_alerts ? 1 : 0
  name                = "${var.name_prefix}-high-latency"
  resource_group_name = var.resource_group_name
  scopes              = [azurerm_application_insights.this.id]
  description         = "Server response time above 3s (5-min average)."
  severity            = 3
  window_size         = "PT5M"
  frequency           = "PT5M"

  criteria {
    metric_namespace = "microsoft.insights/components"
    metric_name      = "requests/duration"
    aggregation      = "Average"
    operator         = "GreaterThan"
    threshold        = 3000
  }

  action {
    action_group_id = azurerm_monitor_action_group.this[0].id
  }
  tags = var.tags
}

output "log_analytics_workspace_id" { value = azurerm_log_analytics_workspace.this.id }
output "instrumentation_key" {
  value     = azurerm_application_insights.this.instrumentation_key
  sensitive = true
}
output "connection_string" {
  value     = azurerm_application_insights.this.connection_string
  sensitive = true
}

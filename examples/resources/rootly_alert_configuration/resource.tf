resource "rootly_alert_configuration" "default" {
  # Requires the org-default-notification-settings feature to be enabled.
  default_user_notification_settings = {
    audible_contact_types = ["call", "sms", "device"] # High urgency
    quiet_contact_types   = ["email", "device"]       # Low urgency
  }

  alert_acknowledgment = {
    timeout_enabled         = true
    timeout_minutes         = 30
    retrigger_manual_alerts = false
  }

  manual_paging_form_settings = ["user", "team", "escalation_policy"]
}

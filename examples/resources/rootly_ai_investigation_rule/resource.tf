resource "rootly_ai_investigation_rule" "checkout_errors" {
  name             = "Checkout error alerts"
  resource_type    = "alert"
  status           = "auto_run"
  cooldown_seconds = 900
  instruction      = "Start with the checkout service's recent deploys."

  conditions {
    field    = "source"
    operator = "is_one_of"
    values   = ["datadog"]
  }

  conditions {
    field    = "payload"
    key      = "service"
    operator = "is_one_of"
    values   = ["checkout"]
  }
}

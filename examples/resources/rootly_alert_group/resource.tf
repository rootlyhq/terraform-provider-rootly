resource "rootly_alert_group" "example" {
  name                 = "Alert group"
  condition_type       = "all"
  time_window          = 10
  group_by_alert_title = true

  attributes {
    json_path = "$.title"
  }

  targets {
    target_type = "Service"
    target_id   = "<Service UUID>"
  }
}

# Apply the rule to alerts for any service, team, escalation policy or functionality.
# Leave `targets` out: the API removes them for anything other than `custom`.
resource "rootly_alert_group" "all_targets" {
  name              = "Alert group for all targets"
  time_window       = 10
  alert_routes_type = "all_targets"

  conditions {
    property_field_type           = "payload"
    property_field_name           = "monitor_id"
    property_field_condition_type = "matches_existing_alert"
  }
}

# Apply the rule to alerts for any destination of one kind.
# Use `all_services`, `all_teams`, `all_eps` (escalation policies) or `all_functionalities`.
resource "rootly_alert_group" "all_services" {
  name              = "Alert group for all services"
  time_window       = 10
  alert_routes_type = "all_services"

  conditions {
    property_field_type           = "payload"
    property_field_name           = "monitor_id"
    property_field_condition_type = "matches_existing_alert"
  }
}

# Apply the rule only to the listed destinations.
resource "rootly_alert_group" "custom" {
  name              = "Alert group for one team"
  time_window       = 10
  alert_routes_type = "custom"

  targets {
    target_type = "Group"
    target_id   = "<Team UUID>"
  }

  conditions {
    property_field_type           = "payload"
    property_field_name           = "monitor_id"
    property_field_condition_type = "matches_existing_alert"
  }
}

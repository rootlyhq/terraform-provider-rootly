resource "rootly_alert_group_order" "example" {
  alert_group_ids = [
    rootly_alert_group.database.id,
    rootly_alert_group.api.id,
    rootly_alert_group.catch_all.id,
  ]
}

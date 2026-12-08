resource "rootly_service" "api" {
  name = "api"
}

# Maintenance window that mutes paging for the api service while it runs.
resource "rootly_incident" "maintenance" {
  title             = "Database upgrade"
  kind              = "scheduled"
  scheduled_for     = "2030-01-01T01:00:00Z"
  scheduled_until   = "2030-01-01T03:00:00Z"
  muted_service_ids = [rootly_service.api.id]
}

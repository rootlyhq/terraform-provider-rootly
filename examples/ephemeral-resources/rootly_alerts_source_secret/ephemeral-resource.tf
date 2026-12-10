resource "rootly_alerts_source" "example" {
  name        = "Example alert source"
  source_type = "generic_webhook"
  skip_secret = true
}

ephemeral "rootly_alerts_source_secret" "example" {
  id = rootly_alerts_source.example.id
}

# Pass the secret to a write-only argument so it never reaches state.
resource "aws_secretsmanager_secret_version" "example" {
  secret_id                = "rootly-alerts-source-secret"
  secret_string_wo         = ephemeral.rootly_alerts_source_secret.example.secret
  secret_string_wo_version = 1
}

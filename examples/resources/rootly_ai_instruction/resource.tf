resource "rootly_ai_instruction" "sre" {
  surface = "sre"
  body    = file("${path.module}/ai-sre-instructions.md")
}

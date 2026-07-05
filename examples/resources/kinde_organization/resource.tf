resource "kinde_organization" "acme" {
  name        = "Acme Corp"
  handle      = "acme_corp"
  external_id = "crm-4213"

  # Branding
  background_color = "#ffffff"
  button_color     = "#0056f1"
  link_color       = "#0056f1"
  theme_code       = "light"

  is_auto_membership_enabled = true
  allowed_domains            = ["https://acme.com"]
}

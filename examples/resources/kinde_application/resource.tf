# A regular server-rendered web application.
resource "kinde_application" "web" {
  name         = "My web app"
  type         = "reg"
  login_uri    = "https://example.com/api/auth/login"
  homepage_uri = "https://example.com"
}

# A machine-to-machine application.
resource "kinde_application" "backend_service" {
  name = "Billing service"
  type = "m2m"
}

output "web_client_id" {
  value = kinde_application.web.client_id
}

resource "kinde_environment_variable" "api_url" {
  key   = "MY_API_URL"
  value = "https://api.example.com"
}

# Secret values are write-only: Kinde never returns them after creation.
resource "kinde_environment_variable" "api_key" {
  key       = "MY_API_KEY"
  value     = var.my_api_key
  is_secret = true
}

terraform {
  required_providers {
    kinde = {
      source = "timwis/kinde"
    }
  }
}

# Credentials can also be supplied via the KINDE_DOMAIN, KINDE_CLIENT_ID and
# KINDE_CLIENT_SECRET environment variables.
provider "kinde" {
  domain        = "https://mybusiness.kinde.com"
  client_id     = var.kinde_client_id
  client_secret = var.kinde_client_secret
}

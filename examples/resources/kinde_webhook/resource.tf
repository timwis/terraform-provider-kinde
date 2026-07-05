resource "kinde_webhook" "user_events" {
  name        = "User events"
  endpoint    = "https://example.com/webhooks/kinde"
  description = "Notify our app about user changes"

  event_types = [
    "user.created",
    "user.updated",
    "user.deleted",
  ]
}

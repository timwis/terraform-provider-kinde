resource "kinde_permission" "read_reports" {
  name        = "Read reports"
  key         = "read:reports"
  description = "Allows read access to reports"
}

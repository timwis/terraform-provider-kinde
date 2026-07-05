data "kinde_organizations" "all" {}

output "organization_codes" {
  value = [for org in data.kinde_organizations.all.organizations : org.code]
}

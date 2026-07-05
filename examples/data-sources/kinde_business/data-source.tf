data "kinde_business" "current" {}

output "business_name" {
  value = data.kinde_business.current.name
}

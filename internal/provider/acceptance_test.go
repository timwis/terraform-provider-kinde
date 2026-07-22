package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// expectUpdate asserts that the plan updates the resource in place rather
// than destroying and recreating it.
func expectUpdate(address string) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
		},
	}
}

// Acceptance tests run real terraform plan/apply cycles against the stateful
// in-memory fake of the Kinde Management API, so they are hermetic and run
// whenever TF_ACC is set. Set TF_ACC=1 and run: make testacc

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"kinde": providerserver.NewProtocol6WithError(New("test")()),
}

func TestAccApplicationResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_application" "test" {
  name = "Acceptance app"
  type = "reg"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("name"), knownvalue.StringExact("Acceptance app")),
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("type"), knownvalue.StringExact("reg")),
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("client_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("client_secret"), knownvalue.NotNull()),
				},
			},
			{
				// In-place update of name and URIs.
				Config: f.providerConfig() + `
resource "kinde_application" "test" {
  name         = "Acceptance app renamed"
  type         = "reg"
  login_uri    = "https://example.com/login"
  homepage_uri = "https://example.com"
}
`,
				ConfigPlanChecks: expectUpdate("kinde_application.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("name"), knownvalue.StringExact("Acceptance app renamed")),
					statecheck.ExpectKnownValue("kinde_application.test", tfjsonpath.New("login_uri"), knownvalue.StringExact("https://example.com/login")),
				},
			},
			{
				ResourceName:            "kinde_application.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_secret", "org_code"},
			},
		},
	})
}

// TestAccApplicationImportThenRename covers the workflow of adopting an
// application that was created outside Terraform: import it, then change only
// its name. The plan must be an in-place update, never a destroy/recreate
// (regression: the write-only org_code attribute used to force replacement on
// every post-import change).
func TestAccApplicationImportThenRename(t *testing.T) {
	f := newFakeKinde(t)
	f.mu.Lock()
	f.applications["app_dashboard"] = map[string]any{
		"id": "app_dashboard", "name": "Dashboard app", "type": "reg",
		"client_id": "app_dashboard", "client_secret": "secret_app_dashboard",
	}
	f.mu.Unlock()

	config := f.providerConfig() + `
resource "kinde_application" "imported" {
  name = "Dashboard app"
  type = "reg"
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       "kinde_application.imported",
				ImportState:        true,
				ImportStateId:      "app_dashboard",
				ImportStatePersist: true,
			},
			{
				Config: f.providerConfig() + `
resource "kinde_application" "imported" {
  name = "Dashboard app renamed"
  type = "reg"
}
`,
				ConfigPlanChecks: expectUpdate("kinde_application.imported"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_application.imported", tfjsonpath.New("name"), knownvalue.StringExact("Dashboard app renamed")),
					statecheck.ExpectKnownValue("kinde_application.imported", tfjsonpath.New("id"), knownvalue.StringExact("app_dashboard")),
				},
			},
		},
	})
}

func TestAccAPIResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_api" "test" {
  name     = "Example API"
  audience = "https://api.example.com"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_api.test", tfjsonpath.New("audience"), knownvalue.StringExact("https://api.example.com")),
					statecheck.ExpectKnownValue("kinde_api.test", tfjsonpath.New("is_management_api"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      "kinde_api.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccOrganizationResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_organization" "test" {
  name             = "Acme Corp"
  handle           = "acme"
  external_id      = "ext-1"
  background_color = "#ffffff"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("name"), knownvalue.StringExact("Acme Corp")),
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("code"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("background_color"), knownvalue.StringExact("#ffffff")),
				},
			},
			{
				Config: f.providerConfig() + `
resource "kinde_organization" "test" {
  name             = "Acme Corp Renamed"
  handle           = "acme"
  external_id      = "ext-1"
  background_color = "#000000"
  allowed_domains  = ["https://acme.com"]
}
`,
				ConfigPlanChecks: expectUpdate("kinde_organization.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("name"), knownvalue.StringExact("Acme Corp Renamed")),
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("background_color"), knownvalue.StringExact("#000000")),
					statecheck.ExpectKnownValue("kinde_organization.test", tfjsonpath.New("allowed_domains"),
						knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("https://acme.com")})),
				},
			},
		},
	})
}

func TestAccRoleResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_role" "test" {
  name        = "Administrator"
  key         = "admin"
  description = "Full access"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_role.test", tfjsonpath.New("key"), knownvalue.StringExact("admin")),
					statecheck.ExpectKnownValue("kinde_role.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: f.providerConfig() + `
resource "kinde_role" "test" {
  name        = "Administrator"
  key         = "admin"
  description = "Full access to everything"
}
`,
				ConfigPlanChecks: expectUpdate("kinde_role.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_role.test", tfjsonpath.New("description"), knownvalue.StringExact("Full access to everything")),
				},
			},
			{
				ResourceName:            "kinde_role.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"assignment_permission_id"},
			},
		},
	})
}

func TestAccPermissionResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_permission" "test" {
  name        = "Read reports"
  key         = "read:reports"
  description = "Allows reading reports"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_permission.test", tfjsonpath.New("key"), knownvalue.StringExact("read:reports")),
					statecheck.ExpectKnownValue("kinde_permission.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: f.providerConfig() + `
resource "kinde_permission" "test" {
  name        = "Read reports v2"
  key         = "read:reports"
  description = "Allows reading reports"
}
`,
				ConfigPlanChecks: expectUpdate("kinde_permission.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_permission.test", tfjsonpath.New("name"), knownvalue.StringExact("Read reports v2")),
				},
			},
			{
				ResourceName:      "kinde_permission.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccWebhookResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_webhook" "test" {
  name        = "My hook"
  endpoint    = "https://example.com/hook"
  event_types = ["user.updated", "user.deleted", "user.created"]
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_webhook.test", tfjsonpath.New("endpoint"), knownvalue.StringExact("https://example.com/hook")),
					// Deliberately configured in non-alphabetical order: the
					// API returns event types sorted, so they are modelled
					// as a set.
					statecheck.ExpectKnownValue("kinde_webhook.test", tfjsonpath.New("event_types"),
						knownvalue.SetExact([]knownvalue.Check{
							knownvalue.StringExact("user.created"),
							knownvalue.StringExact("user.deleted"),
							knownvalue.StringExact("user.updated"),
						})),
				},
			},
			{
				Config: f.providerConfig() + `
resource "kinde_webhook" "test" {
  name        = "My hook renamed"
  endpoint    = "https://example.com/hook"
  event_types = ["user.created"]
}
`,
				ConfigPlanChecks: expectUpdate("kinde_webhook.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_webhook.test", tfjsonpath.New("name"), knownvalue.StringExact("My hook renamed")),
				},
			},
		},
	})
}

func TestAccEnvironmentVariableResource(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_environment_variable" "test" {
  key   = "MY_API_URL"
  value = "https://api.example.com"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_environment_variable.test", tfjsonpath.New("key"), knownvalue.StringExact("MY_API_URL")),
					statecheck.ExpectKnownValue("kinde_environment_variable.test", tfjsonpath.New("is_secret"), knownvalue.Bool(false)),
				},
			},
			{
				Config: f.providerConfig() + `
resource "kinde_environment_variable" "test" {
  key   = "MY_API_URL"
  value = "https://api2.example.com"
}
`,
				ConfigPlanChecks: expectUpdate("kinde_environment_variable.test"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_environment_variable.test", tfjsonpath.New("value"), knownvalue.StringExact("https://api2.example.com")),
				},
			},
		},
	})
}

// TestAccSecretEnvironmentVariable exercises the write-only secret flow: the
// API never returns the value back, and state must keep the configured value.
func TestAccSecretEnvironmentVariable(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_environment_variable" "secret" {
  key       = "MY_SECRET"
  value     = "hunter2"
  is_secret = true
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("kinde_environment_variable.secret", tfjsonpath.New("value"), knownvalue.StringExact("hunter2")),
					statecheck.ExpectKnownValue("kinde_environment_variable.secret", tfjsonpath.New("is_secret"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccDataSources(t *testing.T) {
	f := newFakeKinde(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "kinde_organization" "test" {
  name   = "DS Org"
  handle = "ds-org"
}

resource "kinde_api" "test" {
  name     = "DS API"
  audience = "https://ds.example.com"
}

resource "kinde_application" "test" {
  name = "DS app"
  type = "spa"
}

data "kinde_business" "current" {}

data "kinde_organization" "test" {
  code = kinde_organization.test.code
}

data "kinde_organizations" "all" {
  depends_on = [kinde_organization.test]
}

data "kinde_apis" "all" {
  depends_on = [kinde_api.test]
}

data "kinde_applications" "all" {
  depends_on = [kinde_application.test]
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.kinde_business.current", tfjsonpath.New("code"), knownvalue.StringExact("bus_acctest")),
					statecheck.ExpectKnownValue("data.kinde_organization.test", tfjsonpath.New("name"), knownvalue.StringExact("DS Org")),
					statecheck.ExpectKnownValue("data.kinde_organization.test", tfjsonpath.New("handle"), knownvalue.StringExact("ds-org")),
					statecheck.ExpectKnownValue("data.kinde_organizations.all", tfjsonpath.New("organizations"),
						knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("data.kinde_apis.all", tfjsonpath.New("apis"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("data.kinde_applications.all", tfjsonpath.New("applications"), knownvalue.ListSizeExact(1)),
				},
			},
		},
	})
}

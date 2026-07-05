# Terraform Provider for Kinde

A Terraform provider for managing [Kinde](https://kinde.com) resources via the
[Kinde Management API](https://docs.kinde.com/kinde-apis/management/).

Built with the [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework).
Resource and data source schemas are generated from Kinde's OpenAPI
specification using HashiCorp's [provider code generation tools](https://developer.hashicorp.com/terraform/plugin/code-generation).

## Supported resources

| Resource | Description |
| --- | --- |
| `kinde_api` | APIs (resource servers) |
| `kinde_application` | Applications / clients (reg, spa, m2m, device) |
| `kinde_environment_variable` | Environment variables (including secrets) |
| `kinde_organization` | Organizations, including branding |
| `kinde_permission` | Permissions |
| `kinde_role` | Roles |
| `kinde_webhook` | Webhook subscriptions |

Data sources: `kinde_apis`, `kinde_applications`, `kinde_business`,
`kinde_organization`, `kinde_organizations`.

## Usage

```hcl
terraform {
  required_providers {
    kinde = {
      source = "timwis/kinde"
    }
  }
}

provider "kinde" {
  domain        = "https://mybusiness.kinde.com"
  client_id     = var.kinde_client_id
  client_secret = var.kinde_client_secret
}

resource "kinde_application" "web" {
  name = "My web app"
  type = "reg"
}
```

Credentials can also be provided via the `KINDE_DOMAIN`, `KINDE_CLIENT_ID`,
`KINDE_CLIENT_SECRET` and `KINDE_AUDIENCE` environment variables.

### Authentication

The provider authenticates with the OAuth 2.0 client credentials flow. In
Kinde:

1. [Set up a machine-to-machine (M2M) application](https://docs.kinde.com/developer-tools/kinde-api/connect-to-kinde-api/).
2. Authorize it for the **Kinde Management API** and grant it the scopes for
   the resources you want to manage (e.g. `create:applications`,
   `read:organizations`, ...).
3. Use its client ID and secret in the provider configuration.

See the [docs](./docs) directory for full provider documentation.

## Development

Requirements:

- [Go](https://go.dev) >= 1.24
- [Terraform](https://developer.hashicorp.com/terraform) >= 1.8 (for acceptance tests and docs generation)

Common tasks:

```sh
make build    # compile
make test     # unit tests
make testacc  # acceptance tests (hermetic; runs against an in-memory fake of the Kinde API)
make docs     # regenerate docs/ with tfplugindocs
```

### Code generation

Much of the provider is generated from Kinde's OpenAPI spec
(`openapi/kinde-mgmt-api-specs.yaml`):

1. `generator_config.yml` maps API endpoints to Terraform resources and data
   sources.
2. [`tfplugingen-openapi`](https://github.com/hashicorp/terraform-plugin-codegen-openapi)
   converts the OpenAPI spec into `provider_code_spec.json`.
3. `tools/specflatten` post-processes the spec: Kinde wraps entity responses
   in `{code, message, <entity>}` envelopes, which the tool flattens; it also
   marks secrets as sensitive and fixes up computed/optional semantics.
4. [`tfplugingen-framework`](https://github.com/hashicorp/terraform-plugin-codegen-framework)
   generates the schema code under `internal/provider/resource_*` and
   `internal/provider/datasource_*`.

Regenerate everything with:

```sh
go install github.com/hashicorp/terraform-plugin-codegen-openapi/cmd/tfplugingen-openapi@latest
go install github.com/hashicorp/terraform-plugin-codegen-framework/cmd/tfplugingen-framework@latest
make generate-spec
```

The hand-written parts are the API client (`internal/client`, developed
test-first against `httptest` fakes) and the resource CRUD implementations
(`internal/provider/*_resource.go`), which were driven by acceptance tests
running real `terraform` plan/apply cycles against a stateful in-memory fake
of the Kinde API (`internal/provider/acctest_server_test.go`).

### Testing

- `make test` runs unit tests for the client, the spec-flattening tool, and
  provider schema validation.
- `make testacc` (with `TF_ACC=1`) runs the full acceptance suite. It is
  hermetic — no Kinde account required — because it targets the in-memory
  fake server. Point `TF_ACC_TERRAFORM_PATH` at a Terraform binary if it is
  not on your `PATH`.

## Roadmap

- `kinde_user` resource
- Feature flag resources
- Connection resources
- API scope / application authorization resources

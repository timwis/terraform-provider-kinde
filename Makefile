default: build

.PHONY: build install test testacc generate-spec generate docs fmt lint

build:
	go build -v ./...

install: build
	go install -v .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

# Acceptance tests create real resources in your Kinde business. Requires
# KINDE_DOMAIN, KINDE_CLIENT_ID, KINDE_CLIENT_SECRET to be set.
testacc:
	TF_ACC=1 go test -v -cover -timeout 30m ./internal/provider/

# The HashiCorp code generation tools are tech preview and no longer see
# releases, so pin the exact versions this project was generated with.
TFPLUGINGEN_OPENAPI   = github.com/hashicorp/terraform-plugin-codegen-openapi/cmd/tfplugingen-openapi@v0.3.0
TFPLUGINGEN_FRAMEWORK = github.com/hashicorp/terraform-plugin-codegen-framework/cmd/tfplugingen-framework@v0.4.1

# Regenerate the provider code spec from the OpenAPI spec and the framework
# schema code from the provider code spec.
generate-spec:
	go run $(TFPLUGINGEN_OPENAPI) generate \
		--config generator_config.yml \
		--output provider_code_spec.json \
		openapi/kinde-mgmt-api-specs.yaml
	go run ./tools/specflatten -input provider_code_spec.json -output provider_code_spec.json
	go run $(TFPLUGINGEN_FRAMEWORK) generate all \
		--input provider_code_spec.json \
		--output internal/provider

generate:
	go generate ./...

docs:
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name kinde

fmt:
	gofmt -s -w .

lint:
	go vet ./...

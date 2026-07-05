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

# Regenerate the provider code spec from the OpenAPI spec and the framework
# schema code from the provider code spec. Requires:
#   go install github.com/hashicorp/terraform-plugin-codegen-openapi/cmd/tfplugingen-openapi@latest
#   go install github.com/hashicorp/terraform-plugin-codegen-framework/cmd/tfplugingen-framework@latest
generate-spec:
	tfplugingen-openapi generate \
		--config generator_config.yml \
		--output provider_code_spec.json \
		openapi/kinde-mgmt-api-specs.yaml
	go run ./tools/specflatten -input provider_code_spec.json -output provider_code_spec.json
	tfplugingen-framework generate all \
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

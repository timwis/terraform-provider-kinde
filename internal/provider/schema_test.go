package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// TestResourceSchemas validates every resource schema implementation,
// including the plan modifiers attached on top of the generated schemas.
func TestResourceSchemas(t *testing.T) {
	ctx := context.Background()
	for _, newResource := range (&kindeProvider{}).Resources(ctx) {
		r := newResource()

		metadataResp := resource.MetadataResponse{}
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "kinde"}, &metadataResp)

		t.Run(metadataResp.TypeName, func(t *testing.T) {
			schemaResp := resource.SchemaResponse{}
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("schema diagnostics: %+v", schemaResp.Diagnostics)
			}
			if diags := schemaResp.Schema.ValidateImplementation(ctx); diags.HasError() {
				t.Fatalf("schema validation diagnostics: %+v", diags)
			}
		})
	}
}

// TestDataSourceSchemas validates every data source schema implementation.
func TestDataSourceSchemas(t *testing.T) {
	ctx := context.Background()
	for _, newDataSource := range (&kindeProvider{}).DataSources(ctx) {
		d := newDataSource()

		metadataResp := datasource.MetadataResponse{}
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "kinde"}, &metadataResp)

		t.Run(metadataResp.TypeName, func(t *testing.T) {
			schemaResp := datasource.SchemaResponse{}
			d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("schema diagnostics: %+v", schemaResp.Diagnostics)
			}
			if diags := schemaResp.Schema.ValidateImplementation(ctx); diags.HasError() {
				t.Fatalf("schema validation diagnostics: %+v", diags)
			}
		})
	}
}

func TestProviderSchema(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	schemaResp := fwprovider.SchemaResponse{}
	p.Schema(ctx, fwprovider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %+v", schemaResp.Diagnostics)
	}
	if diags := schemaResp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("schema validation diagnostics: %+v", diags)
	}

	for _, name := range []string{"domain", "client_id", "client_secret", "audience"} {
		if _, ok := schemaResp.Schema.Attributes[name]; !ok {
			t.Errorf("provider schema is missing attribute %q", name)
		}
	}
}

// TestResourceTypeNames pins the public resource type names so accidental
// renames from regenerating code are caught.
func TestResourceTypeNames(t *testing.T) {
	ctx := context.Background()
	want := map[string]bool{
		"kinde_api":                  false,
		"kinde_application":          false,
		"kinde_environment_variable": false,
		"kinde_organization":         false,
		"kinde_permission":           false,
		"kinde_role":                 false,
		"kinde_webhook":              false,
	}
	for _, newResource := range (&kindeProvider{}).Resources(ctx) {
		metadataResp := resource.MetadataResponse{}
		newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "kinde"}, &metadataResp)
		if _, expected := want[metadataResp.TypeName]; !expected {
			t.Errorf("unexpected resource type %q", metadataResp.TypeName)
			continue
		}
		want[metadataResp.TypeName] = true
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("resource type %q was not registered", name)
		}
	}
}

func ExampleNew() {
	p := New("test")()
	resp := fwprovider.MetadataResponse{}
	p.Metadata(context.Background(), fwprovider.MetadataRequest{}, &resp)
	fmt.Println(resp.TypeName)
	// Output: kinde
}

// Package provider implements the Kinde Terraform provider on top of the
// terraform-plugin-framework. Schemas are generated from the Kinde Management
// API OpenAPI specification (see generator_config.yml at the repo root).
package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
)

var _ provider.Provider = (*kindeProvider)(nil)

// New returns a provider factory for the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &kindeProvider{version: version}
	}
}

type kindeProvider struct {
	version string
}

type kindeProviderModel struct {
	Domain       types.String `tfsdk:"domain"`
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	Audience     types.String `tfsdk:"audience"`
}

func (p *kindeProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "kinde"
	resp.Version = p.version
}

func (p *kindeProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Kinde provider manages resources in your [Kinde](https://kinde.com) business " +
			"via the [Kinde Management API](https://docs.kinde.com/kinde-apis/management/). " +
			"Authentication uses the OAuth 2.0 client credentials flow of a machine-to-machine (M2M) " +
			"application that has been authorized for the Management API.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Your Kinde business domain, e.g. `https://mybusiness.kinde.com`. " +
					"May also be set with the `KINDE_DOMAIN` environment variable.",
			},
			"client_id": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "The client ID of an M2M application authorized for the Kinde Management API. " +
					"May also be set with the `KINDE_CLIENT_ID` environment variable.",
			},
			"client_secret": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				MarkdownDescription: "The client secret of the M2M application. " +
					"May also be set with the `KINDE_CLIENT_SECRET` environment variable.",
			},
			"audience": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "The Management API audience. Defaults to `<domain>/api`. " +
					"May also be set with the `KINDE_AUDIENCE` environment variable.",
			},
		},
	}
}

func (p *kindeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config kindeProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := stringOrEnv(config.Domain, "KINDE_DOMAIN")
	clientID := stringOrEnv(config.ClientID, "KINDE_CLIENT_ID")
	clientSecret := stringOrEnv(config.ClientSecret, "KINDE_CLIENT_SECRET")
	audience := stringOrEnv(config.Audience, "KINDE_AUDIENCE")

	if domain == "" {
		resp.Diagnostics.AddAttributeError(path.Root("domain"), "Missing Kinde domain",
			"Set the domain provider attribute or the KINDE_DOMAIN environment variable, "+
				"e.g. https://mybusiness.kinde.com.")
	}
	if clientID == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_id"), "Missing Kinde client ID",
			"Set the client_id provider attribute or the KINDE_CLIENT_ID environment variable.")
	}
	if clientSecret == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_secret"), "Missing Kinde client secret",
			"Set the client_secret provider attribute or the KINDE_CLIENT_SECRET environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c, err := client.New(client.Config{
		Domain:       domain,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Audience:     audience,
		UserAgent:    fmt.Sprintf("terraform-provider-kinde/%s", p.version),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Kinde API client", err.Error())
		return
	}

	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *kindeProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAPIResource,
		NewApplicationResource,
		NewEnvironmentVariableResource,
		NewOrganizationResource,
		NewPermissionResource,
		NewRoleResource,
		NewWebhookResource,
	}
}

func (p *kindeProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAPIsDataSource,
		NewApplicationsDataSource,
		NewBusinessDataSource,
		NewOrganizationDataSource,
		NewOrganizationsDataSource,
	}
}

func stringOrEnv(v types.String, envVar string) string {
	if !v.IsNull() && !v.IsUnknown() {
		return v.ValueString()
	}
	return os.Getenv(envVar)
}

// resourceClient extracts the configured *client.Client for resources.
func resourceClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected resource configure type",
			fmt.Sprintf("Expected *client.Client, got %T. This is a bug in the provider.", req.ProviderData))
		return nil
	}
	return c
}

// datasourceClient extracts the configured *client.Client for data sources.
func datasourceClient(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected data source configure type",
			fmt.Sprintf("Expected *client.Client, got %T. This is a bug in the provider.", req.ProviderData))
		return nil
	}
	return c
}

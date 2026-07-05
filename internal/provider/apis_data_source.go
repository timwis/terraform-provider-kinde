package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/datasource_apis"
)

var (
	_ datasource.DataSource              = (*apisDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*apisDataSource)(nil)
)

// NewAPIsDataSource returns the kinde_apis data source.
func NewAPIsDataSource() datasource.DataSource {
	return &apisDataSource{}
}

type apisDataSource struct {
	client *client.Client
}

func (d *apisDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_apis"
}

func (d *apisDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_apis.ApisDataSourceSchema(ctx)
}

func (d *apisDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = datasourceClient(req, resp)
}

func (d *apisDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	apis, err := d.client.ListAPIs(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list APIs", err.Error())
		return
	}

	attrTypes := datasource_apis.ApisValue{}.AttributeTypes(ctx)
	scopeAttrTypes := datasource_apis.ScopesValue{}.AttributeTypes(ctx)
	values := make([]attr.Value, 0, len(apis))
	for _, a := range apis {
		scopeValues := make([]attr.Value, 0, len(a.Scopes))
		for _, s := range a.Scopes {
			sv, diags := datasource_apis.NewScopesValue(scopeAttrTypes, map[string]attr.Value{
				"id":  types.StringValue(s.ID),
				"key": types.StringValue(s.Key),
			})
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			scopeValues = append(scopeValues, sv)
		}
		scopes, diags := types.ListValue(datasource_apis.ScopesValue{}.Type(ctx), scopeValues)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		v, diags := datasource_apis.NewApisValue(attrTypes, map[string]attr.Value{
			"id":                types.StringValue(a.ID),
			"name":              types.StringValue(a.Name),
			"audience":          types.StringValue(a.Audience),
			"is_management_api": types.BoolValue(a.IsManagementAPI),
			"scopes":            scopes,
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		values = append(values, v)
	}

	list, diags := types.ListValue(datasource_apis.ApisValue{}.Type(ctx), values)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := datasource_apis.ApisModel{Apis: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

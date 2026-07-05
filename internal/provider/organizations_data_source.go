package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/datasource_organizations"
)

var (
	_ datasource.DataSource              = (*organizationsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*organizationsDataSource)(nil)
)

// NewOrganizationsDataSource returns the kinde_organizations data source.
func NewOrganizationsDataSource() datasource.DataSource {
	return &organizationsDataSource{}
}

type organizationsDataSource struct {
	client *client.Client
}

func (d *organizationsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organizations"
}

func (d *organizationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_organizations.OrganizationsDataSourceSchema(ctx)
}

func (d *organizationsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = datasourceClient(req, resp)
}

func (d *organizationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	orgs, err := d.client.ListOrganizations(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list organizations", err.Error())
		return
	}

	attrTypes := datasource_organizations.OrganizationsValue{}.AttributeTypes(ctx)
	values := make([]attr.Value, 0, len(orgs))
	for _, o := range orgs {
		v, diags := datasource_organizations.NewOrganizationsValue(attrTypes, map[string]attr.Value{
			"code":                       types.StringValue(o.Code),
			"name":                       types.StringValue(o.Name),
			"handle":                     types.StringPointerValue(o.Handle),
			"external_id":                types.StringPointerValue(o.ExternalID),
			"is_default":                 types.BoolValue(o.IsDefault),
			"is_auto_membership_enabled": types.BoolValue(o.IsAutoMembershipEnabled),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		values = append(values, v)
	}

	list, diags := types.ListValue(datasource_organizations.OrganizationsValue{}.Type(ctx), values)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := datasource_organizations.OrganizationsModel{Organizations: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

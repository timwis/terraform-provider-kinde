package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/datasource_applications"
)

var (
	_ datasource.DataSource              = (*applicationsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*applicationsDataSource)(nil)
)

// NewApplicationsDataSource returns the kinde_applications data source.
func NewApplicationsDataSource() datasource.DataSource {
	return &applicationsDataSource{}
}

type applicationsDataSource struct {
	client *client.Client
}

func (d *applicationsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_applications"
}

func (d *applicationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_applications.ApplicationsDataSourceSchema(ctx)
}

func (d *applicationsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = datasourceClient(req, resp)
}

func (d *applicationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	apps, err := d.client.ListApplications(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list applications", err.Error())
		return
	}

	attrTypes := datasource_applications.ApplicationsValue{}.AttributeTypes(ctx)
	values := make([]attr.Value, 0, len(apps))
	for _, a := range apps {
		v, diags := datasource_applications.NewApplicationsValue(attrTypes, map[string]attr.Value{
			"id":   types.StringValue(a.ID),
			"name": types.StringValue(a.Name),
			"type": types.StringValue(a.Type),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		values = append(values, v)
	}

	list, diags := types.ListValue(datasource_applications.ApplicationsValue{}.Type(ctx), values)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := datasource_applications.ApplicationsModel{Applications: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

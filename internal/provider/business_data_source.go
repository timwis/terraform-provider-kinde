package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/datasource_business"
)

var (
	_ datasource.DataSource              = (*businessDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*businessDataSource)(nil)
)

// NewBusinessDataSource returns the kinde_business data source.
func NewBusinessDataSource() datasource.DataSource {
	return &businessDataSource{}
}

type businessDataSource struct {
	client *client.Client
}

func (d *businessDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_business"
}

func (d *businessDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_business.BusinessDataSourceSchema(ctx)
}

func (d *businessDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = datasourceClient(req, resp)
}

func (d *businessDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	biz, err := d.client.GetBusiness(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read business", err.Error())
		return
	}

	state := datasource_business.BusinessModel{
		Code:             types.StringValue(biz.Code),
		Name:             types.StringValue(biz.Name),
		Phone:            types.StringPointerValue(biz.Phone),
		Email:            types.StringPointerValue(biz.Email),
		Industry:         types.StringPointerValue(biz.Industry),
		Timezone:         types.StringPointerValue(biz.Timezone),
		PrivacyUrl:       types.StringPointerValue(biz.PrivacyURL),
		TermsUrl:         types.StringPointerValue(biz.TermsURL),
		HasClickwrap:     types.BoolPointerValue(biz.HasClickwrap),
		HasKindeBranding: types.BoolPointerValue(biz.HasKindeBranding),
		CreatedOn:        types.StringPointerValue(biz.CreatedOn),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

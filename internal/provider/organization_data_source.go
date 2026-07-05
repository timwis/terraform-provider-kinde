package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/datasource_organization"
)

var (
	_ datasource.DataSource              = (*organizationDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*organizationDataSource)(nil)
)

// NewOrganizationDataSource returns the kinde_organization data source.
func NewOrganizationDataSource() datasource.DataSource {
	return &organizationDataSource{}
}

type organizationDataSource struct {
	client *client.Client
}

func (d *organizationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (d *organizationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_organization.OrganizationDataSourceSchema(ctx)
}

func (d *organizationDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = datasourceClient(req, resp)
}

// colorObject builds the generated color object value from an API color.
func colorObject[T any](
	c *client.Color,
	attrTypes map[string]attr.Type,
	newValue func(map[string]attr.Type, map[string]attr.Value) (T, diag.Diagnostics),
	newNull func() T,
) (T, diag.Diagnostics) {
	if c == nil {
		return newNull(), nil
	}
	return newValue(attrTypes, map[string]attr.Value{
		"raw": types.StringValue(c.Raw),
		"hex": types.StringValue(c.Hex),
		"hsl": types.StringValue(c.Hsl),
	})
}

func (d *organizationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config datasource_organization.OrganizationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An empty code returns the default organization.
	org, err := d.client.GetOrganization(ctx, config.Code.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read organization", err.Error())
		return
	}

	state := config
	state.Code = types.StringValue(org.Code)
	state.Name = types.StringPointerValue(org.Name)
	state.Handle = types.StringPointerValue(org.Handle)
	state.ExternalId = types.StringPointerValue(org.ExternalID)
	state.IsDefault = types.BoolPointerValue(org.IsDefault)
	state.IsSuspended = types.BoolPointerValue(org.IsSuspended)
	state.IsAutoMembershipEnabled = types.BoolPointerValue(org.IsAutoMembershipEnabled)
	state.IsAllowRegistrations = types.BoolNull()
	state.ThemeCode = types.StringPointerValue(org.ThemeCode)
	state.ColorScheme = types.StringPointerValue(org.ColorScheme)
	state.ButtonBorderRadius = types.Int64PointerValue(org.ButtonBorderRadius)
	state.CardBorderRadius = types.Int64PointerValue(org.CardBorderRadius)
	state.InputBorderRadius = types.Int64PointerValue(org.InputBorderRadius)
	state.FaviconSvg = types.StringPointerValue(org.FaviconSvg)
	state.FaviconFallback = types.StringPointerValue(org.FaviconFallback)
	state.Logo = types.StringPointerValue(org.Logo)
	state.LogoDark = types.StringPointerValue(org.LogoDark)
	state.SenderName = types.StringPointerValue(org.SenderName)
	state.SenderEmail = types.StringPointerValue(org.SenderEmail)
	state.CreatedOn = types.StringPointerValue(org.CreatedOn)
	state.SuspendedOn = types.StringPointerValue(org.SuspendedOn)

	domains, diags := listFromStrings(ctx, org.AllowedDomains)
	resp.Diagnostics.Append(diags...)
	state.AllowedDomains = domains

	state.BackgroundColor, diags = colorObject(org.BackgroundColor,
		datasource_organization.BackgroundColorValue{}.AttributeTypes(ctx),
		datasource_organization.NewBackgroundColorValue,
		datasource_organization.NewBackgroundColorValueNull)
	resp.Diagnostics.Append(diags...)

	state.BackgroundColorDark, diags = colorObject(org.BackgroundColorDark,
		datasource_organization.BackgroundColorDarkValue{}.AttributeTypes(ctx),
		datasource_organization.NewBackgroundColorDarkValue,
		datasource_organization.NewBackgroundColorDarkValueNull)
	resp.Diagnostics.Append(diags...)

	state.ButtonColor, diags = colorObject(org.ButtonColor,
		datasource_organization.ButtonColorValue{}.AttributeTypes(ctx),
		datasource_organization.NewButtonColorValue,
		datasource_organization.NewButtonColorValueNull)
	resp.Diagnostics.Append(diags...)

	state.ButtonColorDark, diags = colorObject(org.ButtonColorDark,
		datasource_organization.ButtonColorDarkValue{}.AttributeTypes(ctx),
		datasource_organization.NewButtonColorDarkValue,
		datasource_organization.NewButtonColorDarkValueNull)
	resp.Diagnostics.Append(diags...)

	state.ButtonTextColor, diags = colorObject(org.ButtonTextColor,
		datasource_organization.ButtonTextColorValue{}.AttributeTypes(ctx),
		datasource_organization.NewButtonTextColorValue,
		datasource_organization.NewButtonTextColorValueNull)
	resp.Diagnostics.Append(diags...)

	state.ButtonTextColorDark, diags = colorObject(org.ButtonTextColorDark,
		datasource_organization.ButtonTextColorDarkValue{}.AttributeTypes(ctx),
		datasource_organization.NewButtonTextColorDarkValue,
		datasource_organization.NewButtonTextColorDarkValueNull)
	resp.Diagnostics.Append(diags...)

	state.LinkColor, diags = colorObject(org.LinkColor,
		datasource_organization.LinkColorValue{}.AttributeTypes(ctx),
		datasource_organization.NewLinkColorValue,
		datasource_organization.NewLinkColorValueNull)
	resp.Diagnostics.Append(diags...)

	state.LinkColorDark, diags = colorObject(org.LinkColorDark,
		datasource_organization.LinkColorDarkValue{}.AttributeTypes(ctx),
		datasource_organization.NewLinkColorDarkValue,
		datasource_organization.NewLinkColorDarkValueNull)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

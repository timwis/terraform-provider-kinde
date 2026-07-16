package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_organization"
)

var (
	_ resource.Resource                = (*organizationResource)(nil)
	_ resource.ResourceWithConfigure   = (*organizationResource)(nil)
	_ resource.ResourceWithImportState = (*organizationResource)(nil)
)

// NewOrganizationResource returns the kinde_organization resource.
func NewOrganizationResource() resource.Resource {
	return &organizationResource{}
}

type organizationResource struct {
	client *client.Client
}

func (r *organizationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (r *organizationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_organization.OrganizationResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde organization, including branding and membership settings. The organization is identified by its `code`."
	useStateForUnknown(s.Attributes, "code", "created_on")
	// Everything below only changes in response to configuration (or via the
	// dashboard, which the plan-time refresh picks up). suspended_on and
	// color_scheme are deliberately absent: the server derives them from
	// is_suspended and theme_code, so they may genuinely change during an
	// apply and must stay "(known after apply)".
	useStateForUnknownKeepNull(s.Attributes,
		"handle", "external_id", "is_auto_membership_enabled", "is_suspended",
		"background_color", "background_color_dark", "button_color", "button_color_dark",
		"button_text_color", "button_text_color_dark", "link_color", "link_color_dark",
		"theme_code", "sender_name", "sender_email", "allowed_domains",
		"button_border_radius", "card_border_radius", "input_border_radius",
		"favicon_svg", "favicon_fallback", "logo", "logo_dark", "is_default")
	resp.Schema = s
}

func (r *organizationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *organizationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_organization.OrganizationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	code, err := r.client.CreateOrganization(ctx, client.CreateOrganizationRequest{
		Name:                    plan.Name.ValueString(),
		Handle:                  strPtr(plan.Handle),
		ExternalID:              strPtr(plan.ExternalId),
		IsAutoMembershipEnabled: boolPtr(plan.IsAutoMembershipEnabled),
		BackgroundColor:         strPtr(plan.BackgroundColor),
		BackgroundColorDark:     strPtr(plan.BackgroundColorDark),
		ButtonColor:             strPtr(plan.ButtonColor),
		ButtonColorDark:         strPtr(plan.ButtonColorDark),
		ButtonTextColor:         strPtr(plan.ButtonTextColor),
		ButtonTextColorDark:     strPtr(plan.ButtonTextColorDark),
		LinkColor:               strPtr(plan.LinkColor),
		LinkColorDark:           strPtr(plan.LinkColorDark),
		ThemeCode:               strPtr(plan.ThemeCode),
		SenderName:              strPtr(plan.SenderName),
		SenderEmail:             strPtr(plan.SenderEmail),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create organization", err.Error())
		return
	}

	// Fields the create endpoint does not accept are applied with a
	// follow-up update.
	allowedDomains, diags := stringsFromList(ctx, plan.AllowedDomains)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(allowedDomains) > 0 || plan.IsSuspended.ValueBool() {
		err := r.client.UpdateOrganization(ctx, code, client.UpdateOrganizationRequest{
			AllowedDomains: allowedDomains,
			IsSuspended:    boolPtr(plan.IsSuspended),
		})
		if err != nil {
			resp.Diagnostics.AddError("Unable to apply organization settings",
				"Organization "+code+" was created but a follow-up update failed: "+err.Error())
			return
		}
	}

	state, err := r.readIntoModel(ctx, code, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read organization after create", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *organizationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_organization.OrganizationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState, err := r.readIntoModel(ctx, state.Code.ValueString(), &state)
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read organization", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *organizationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_organization.OrganizationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	allowedDomains, diags := stringsFromList(ctx, plan.AllowedDomains)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdateOrganization(ctx, plan.Code.ValueString(), client.UpdateOrganizationRequest{
		Name:                    strPtr(plan.Name),
		Handle:                  strPtr(plan.Handle),
		ExternalID:              strPtr(plan.ExternalId),
		IsAutoMembershipEnabled: boolPtr(plan.IsAutoMembershipEnabled),
		IsSuspended:             boolPtr(plan.IsSuspended),
		AllowedDomains:          allowedDomains,
		BackgroundColor:         strPtr(plan.BackgroundColor),
		BackgroundColorDark:     strPtr(plan.BackgroundColorDark),
		ButtonColor:             strPtr(plan.ButtonColor),
		ButtonColorDark:         strPtr(plan.ButtonColorDark),
		ButtonTextColor:         strPtr(plan.ButtonTextColor),
		ButtonTextColorDark:     strPtr(plan.ButtonTextColorDark),
		LinkColor:               strPtr(plan.LinkColor),
		LinkColorDark:           strPtr(plan.LinkColorDark),
		ThemeCode:               strPtr(plan.ThemeCode),
		SenderName:              strPtr(plan.SenderName),
		SenderEmail:             strPtr(plan.SenderEmail),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update organization", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, plan.Code.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read organization after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *organizationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_organization.OrganizationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteOrganization(ctx, state.Code.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete organization", err.Error())
	}
}

func (r *organizationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("code"), req, resp)
}

func (r *organizationResource) readIntoModel(ctx context.Context, code string, prior *resource_organization.OrganizationModel) (*resource_organization.OrganizationModel, error) {
	org, err := r.client.GetOrganization(ctx, code)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Code = types.StringValue(org.Code)
	m.Name = types.StringPointerValue(org.Name)
	m.Handle = types.StringPointerValue(org.Handle)
	m.ExternalId = types.StringPointerValue(org.ExternalID)
	m.IsDefault = types.BoolPointerValue(org.IsDefault)
	m.IsSuspended = types.BoolPointerValue(org.IsSuspended)
	m.IsAutoMembershipEnabled = types.BoolPointerValue(org.IsAutoMembershipEnabled)
	m.BackgroundColor = keepNullForEmpty(prior.BackgroundColor, org.BackgroundColor.RawOrNil())
	m.BackgroundColorDark = keepNullForEmpty(prior.BackgroundColorDark, org.BackgroundColorDark.RawOrNil())
	m.ButtonColor = keepNullForEmpty(prior.ButtonColor, org.ButtonColor.RawOrNil())
	m.ButtonColorDark = keepNullForEmpty(prior.ButtonColorDark, org.ButtonColorDark.RawOrNil())
	m.ButtonTextColor = keepNullForEmpty(prior.ButtonTextColor, org.ButtonTextColor.RawOrNil())
	m.ButtonTextColorDark = keepNullForEmpty(prior.ButtonTextColorDark, org.ButtonTextColorDark.RawOrNil())
	m.LinkColor = keepNullForEmpty(prior.LinkColor, org.LinkColor.RawOrNil())
	m.LinkColorDark = keepNullForEmpty(prior.LinkColorDark, org.LinkColorDark.RawOrNil())
	m.ThemeCode = keepNullForEmpty(prior.ThemeCode, org.ThemeCode)
	m.ColorScheme = types.StringPointerValue(org.ColorScheme)
	m.ButtonBorderRadius = types.Int64PointerValue(org.ButtonBorderRadius)
	m.CardBorderRadius = types.Int64PointerValue(org.CardBorderRadius)
	m.InputBorderRadius = types.Int64PointerValue(org.InputBorderRadius)
	m.FaviconSvg = types.StringPointerValue(org.FaviconSvg)
	m.FaviconFallback = types.StringPointerValue(org.FaviconFallback)
	m.Logo = types.StringPointerValue(org.Logo)
	m.LogoDark = types.StringPointerValue(org.LogoDark)
	m.SenderName = keepNullForEmpty(prior.SenderName, org.SenderName)
	m.SenderEmail = keepNullForEmpty(prior.SenderEmail, org.SenderEmail)
	m.CreatedOn = types.StringPointerValue(org.CreatedOn)
	m.SuspendedOn = types.StringPointerValue(org.SuspendedOn)

	// The API only returns allowed_domains when set; normalise an absent
	// list to the prior value to avoid spurious diffs.
	if org.AllowedDomains != nil {
		domains, diags := listFromStrings(ctx, org.AllowedDomains)
		if diags.HasError() {
			return nil, errors.New(diagsError(diags))
		}
		m.AllowedDomains = domains
	} else if prior.AllowedDomains.IsUnknown() {
		m.AllowedDomains = types.ListNull(types.StringType)
	}

	return &m, nil
}

// keepNullForEmpty reconciles an optional+computed string with the API
// response: a real API value wins; an empty or absent API value resolves to
// null when nothing was configured, and otherwise keeps the prior value (the
// API does not echo every field back).
func keepNullForEmpty(prior types.String, apiValue *string) types.String {
	if apiValue != nil && *apiValue != "" {
		return types.StringValue(*apiValue)
	}
	if prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}

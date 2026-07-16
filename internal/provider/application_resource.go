package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_application"
)

var (
	_ resource.Resource                = (*applicationResource)(nil)
	_ resource.ResourceWithConfigure   = (*applicationResource)(nil)
	_ resource.ResourceWithImportState = (*applicationResource)(nil)
)

// NewApplicationResource returns the kinde_application resource.
func NewApplicationResource() resource.Resource {
	return &applicationResource{}
}

type applicationResource struct {
	client *client.Client
}

func (r *applicationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application"
}

func (r *applicationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_application.ApplicationResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde application (client). The `client_id` and `client_secret` are exported for use in your app's configuration."

	// The API has no way to change these after creation.
	requiresReplace(s.Attributes, "type", "org_code")
	// Stop stable computed values from showing as "(known after apply)" on
	// every update.
	useStateForUnknown(s.Attributes, "id", "client_id", "client_secret")
	// These only change in response to configuration, so keep the prior
	// value (including null) instead of planning "(known after apply)".
	useStateForUnknownKeepNull(s.Attributes, "login_uri", "homepage_uri", "has_cancel_button")

	resp.Schema = s
}

func (r *applicationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *applicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_application.ApplicationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateApplication(ctx, client.CreateApplicationRequest{
		Name:    plan.Name.ValueString(),
		Type:    plan.Type.ValueString(),
		OrgCode: strPtr(plan.OrgCode),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create application", err.Error())
		return
	}

	// The create response only contains id and credentials; login_uri and
	// homepage_uri must be applied with a follow-up update.
	if !plan.LoginUri.IsNull() && !plan.LoginUri.IsUnknown() ||
		!plan.HomepageUri.IsNull() && !plan.HomepageUri.IsUnknown() {
		err := r.client.UpdateApplication(ctx, created.ID, client.UpdateApplicationRequest{
			LoginURI:    strPtr(plan.LoginUri),
			HomepageURI: strPtr(plan.HomepageUri),
		})
		if err != nil {
			resp.Diagnostics.AddError("Unable to set application URIs",
				fmt.Sprintf("Application %s was created but updating its URIs failed: %s", created.ID, err))
			return
		}
	}

	state, err := r.readIntoModel(ctx, created.ID, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read application after create", err.Error())
		return
	}
	// The full client secret is only returned by the create response.
	if created.ClientSecret != nil {
		state.ClientSecret = types.StringPointerValue(created.ClientSecret)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *applicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_application.ApplicationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState, err := r.readIntoModel(ctx, state.Id.ValueString(), &state)
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read application", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *applicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_application.ApplicationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdateApplication(ctx, plan.Id.ValueString(), client.UpdateApplicationRequest{
		Name:        strPtr(plan.Name),
		LoginURI:    strPtr(plan.LoginUri),
		HomepageURI: strPtr(plan.HomepageUri),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update application", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, plan.Id.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read application after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *applicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_application.ApplicationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteApplication(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete application", err.Error())
	}
}

func (r *applicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// readIntoModel fetches the application and maps it onto a copy of prior,
// preserving values the API does not return.
func (r *applicationResource) readIntoModel(ctx context.Context, id string, prior *resource_application.ApplicationModel) (*resource_application.ApplicationModel, error) {
	app, err := r.client.GetApplication(ctx, id)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Id = types.StringValue(app.ID)
	m.Name = types.StringPointerValue(app.Name)
	// Keep the prior type when the response omits it: the type of an
	// existing application can never change, and overwriting it with null
	// would force a replacement on the next plan.
	if app.Type != nil {
		m.Type = types.StringPointerValue(app.Type)
	}
	m.ClientId = types.StringPointerValue(app.ClientID)
	m.LoginUri = types.StringPointerValue(app.LoginURI)
	m.HomepageUri = types.StringPointerValue(app.HomepageURI)
	m.HasCancelButton = types.BoolPointerValue(app.HasCancelButton)
	// The get response truncates the client secret, so keep the value
	// captured at create time when we have one.
	if prior.ClientSecret.IsNull() || prior.ClientSecret.IsUnknown() {
		m.ClientSecret = types.StringPointerValue(app.ClientSecret)
	}
	// org_code is create-only and never returned by the API, so the prior
	// value is carried over as-is.
	return &m, nil
}

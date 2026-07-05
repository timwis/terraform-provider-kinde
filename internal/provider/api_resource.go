package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_api"
)

var (
	_ resource.Resource                = (*apiResource)(nil)
	_ resource.ResourceWithConfigure   = (*apiResource)(nil)
	_ resource.ResourceWithImportState = (*apiResource)(nil)
)

// NewAPIResource returns the kinde_api resource.
func NewAPIResource() resource.Resource {
	return &apiResource{}
}

type apiResource struct {
	client *client.Client
}

func (r *apiResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api"
}

func (r *apiResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_api.ApiResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde API (resource server) that your applications can request access to. Changing any attribute forces a new API to be registered."

	// The API has no update endpoint, so every configurable change forces
	// replacement.
	requiresReplace(s.Attributes, "name", "audience")
	useStateForUnknown(s.Attributes, "id", "is_management_api")

	resp.Schema = s
}

func (r *apiResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *apiResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_api.ApiModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateAPI(ctx, client.CreateAPIRequest{
		Name:     plan.Name.ValueString(),
		Audience: plan.Audience.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create API", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, created.ID, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read API after create", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *apiResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_api.ApiModel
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
		resp.Diagnostics.AddError("Unable to read API", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *apiResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// All configurable attributes require replacement; Update exists only to
	// satisfy the interface and should never be reached.
	resp.Diagnostics.AddError("Unable to update API",
		"Kinde APIs cannot be updated in place. This is a bug in the provider; please report it.")
}

func (r *apiResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_api.ApiModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteAPI(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete API", err.Error())
	}
}

func (r *apiResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *apiResource) readIntoModel(ctx context.Context, id string, prior *resource_api.ApiModel) (*resource_api.ApiModel, error) {
	api, err := r.client.GetAPI(ctx, id)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Id = types.StringValue(api.ID)
	m.Name = types.StringPointerValue(api.Name)
	m.Audience = types.StringPointerValue(api.Audience)
	m.IsManagementApi = types.BoolPointerValue(api.IsManagementAPI)
	return &m, nil
}

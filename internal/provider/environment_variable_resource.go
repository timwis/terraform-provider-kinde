package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_environment_variable"
)

var (
	_ resource.Resource                = (*environmentVariableResource)(nil)
	_ resource.ResourceWithConfigure   = (*environmentVariableResource)(nil)
	_ resource.ResourceWithImportState = (*environmentVariableResource)(nil)
)

// NewEnvironmentVariableResource returns the kinde_environment_variable resource.
func NewEnvironmentVariableResource() resource.Resource {
	return &environmentVariableResource{}
}

type environmentVariableResource struct {
	client *client.Client
}

func (r *environmentVariableResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_environment_variable"
}

func (r *environmentVariableResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_environment_variable.EnvironmentVariableResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde environment variable. Variables marked `is_secret` are write-only: Kinde never returns their value, so Terraform keeps the configured value in state."
	useStateForUnknown(s.Attributes, "id", "created_on")
	useStateForUnknownKeepNull(s.Attributes, "is_secret")
	resp.Schema = s
}

func (r *environmentVariableResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *environmentVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_environment_variable.EnvironmentVariableModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateEnvironmentVariable(ctx, client.CreateEnvironmentVariableRequest{
		Key:      plan.Key.ValueString(),
		Value:    plan.Value.ValueString(),
		IsSecret: boolPtr(plan.IsSecret),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create environment variable", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, created.ID, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read environment variable after create", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *environmentVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_environment_variable.EnvironmentVariableModel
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
		resp.Diagnostics.AddError("Unable to read environment variable", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *environmentVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_environment_variable.EnvironmentVariableModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdateEnvironmentVariable(ctx, plan.Id.ValueString(), client.UpdateEnvironmentVariableRequest{
		Key:      strPtr(plan.Key),
		Value:    strPtr(plan.Value),
		IsSecret: boolPtr(plan.IsSecret),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update environment variable", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, plan.Id.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read environment variable after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *environmentVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_environment_variable.EnvironmentVariableModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteEnvironmentVariable(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete environment variable", err.Error())
	}
}

func (r *environmentVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *environmentVariableResource) readIntoModel(ctx context.Context, id string, prior *resource_environment_variable.EnvironmentVariableModel) (*resource_environment_variable.EnvironmentVariableModel, error) {
	v, err := r.client.GetEnvironmentVariable(ctx, id)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Id = types.StringValue(v.ID)
	m.Key = types.StringValue(v.Key)
	m.IsSecret = types.BoolValue(v.IsSecret)
	m.CreatedOn = types.StringPointerValue(v.CreatedOn)
	// Secret values are write-only: the API returns null, so keep the
	// configured value in state to avoid perpetual drift.
	if v.Value != nil {
		m.Value = types.StringValue(*v.Value)
	}
	return &m, nil
}

package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_role"
)

var (
	_ resource.Resource                = (*roleResource)(nil)
	_ resource.ResourceWithConfigure   = (*roleResource)(nil)
	_ resource.ResourceWithImportState = (*roleResource)(nil)
)

// NewRoleResource returns the kinde_role resource.
func NewRoleResource() resource.Resource {
	return &roleResource{}
}

type roleResource struct {
	client *client.Client
}

func (r *roleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (r *roleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_role.RoleResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde role. Assign permissions to roles via the Kinde dashboard or API."
	useStateForUnknown(s.Attributes, "id")
	useStateForUnknownKeepNull(s.Attributes, "name", "key", "description", "is_default_role")
	resp.Schema = s
}

func (r *roleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *roleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_role.RoleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateRole(ctx, client.CreateRoleRequest{
		Name:                   plan.Name.ValueString(),
		Key:                    plan.Key.ValueString(),
		Description:            strPtr(plan.Description),
		IsDefaultRole:          boolPtr(plan.IsDefaultRole),
		AssignmentPermissionID: strPtr(plan.AssignmentPermissionId),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create role", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, created.ID, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read role after create", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *roleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_role.RoleModel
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
		resp.Diagnostics.AddError("Unable to read role", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *roleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_role.RoleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdateRole(ctx, plan.Id.ValueString(), client.UpdateRoleRequest{
		Name:                   plan.Name.ValueString(),
		Key:                    plan.Key.ValueString(),
		Description:            strPtr(plan.Description),
		IsDefaultRole:          boolPtr(plan.IsDefaultRole),
		AssignmentPermissionID: strPtr(plan.AssignmentPermissionId),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update role", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, plan.Id.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read role after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *roleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_role.RoleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteRole(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete role", err.Error())
	}
}

func (r *roleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *roleResource) readIntoModel(ctx context.Context, id string, prior *resource_role.RoleModel) (*resource_role.RoleModel, error) {
	role, err := r.client.GetRole(ctx, id)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Id = types.StringValue(role.ID)
	m.Key = types.StringPointerValue(role.Key)
	m.Name = types.StringPointerValue(role.Name)
	m.Description = types.StringPointerValue(role.Description)
	m.IsDefaultRole = types.BoolPointerValue(role.IsDefaultRole)
	// assignment_permission_id is write-only in the API, so the prior value
	// is carried over as-is.
	return &m, nil
}

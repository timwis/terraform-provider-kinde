package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_permission"
)

var (
	_ resource.Resource                = (*permissionResource)(nil)
	_ resource.ResourceWithConfigure   = (*permissionResource)(nil)
	_ resource.ResourceWithImportState = (*permissionResource)(nil)
)

// NewPermissionResource returns the kinde_permission resource.
func NewPermissionResource() resource.Resource {
	return &permissionResource{}
}

type permissionResource struct {
	client *client.Client
}

func (r *permissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_permission"
}

func (r *permissionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_permission.PermissionResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde permission that can be assigned to roles and users."
	useStateForUnknown(s.Attributes, "id")
	useStateForUnknownKeepNull(s.Attributes, "name", "key", "description")
	resp.Schema = s
}

func (r *permissionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *permissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_permission.PermissionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.Key.IsNull() || plan.Name.IsNull() {
		resp.Diagnostics.AddError("Missing permission attributes",
			"Both key and name must be set to create a permission.")
		return
	}

	err := r.client.CreatePermission(ctx, client.PermissionRequest{
		Name:        plan.Name.ValueString(),
		Key:         plan.Key.ValueString(),
		Description: strPtr(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create permission", err.Error())
		return
	}

	// The create response does not include the new permission's ID, so
	// resolve it by key.
	perm, err := r.client.FindPermissionByKey(ctx, plan.Key.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to look up permission after create",
			fmt.Sprintf("The permission was created but looking it up by key %q failed: %s",
				plan.Key.ValueString(), err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, permissionModelFrom(perm, &plan))...)
}

func (r *permissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_permission.PermissionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	perm, err := r.client.FindPermissionByID(ctx, state.Id.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read permission", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, permissionModelFrom(perm, &state))...)
}

func (r *permissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_permission.PermissionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdatePermission(ctx, plan.Id.ValueString(), client.PermissionRequest{
		Name:        plan.Name.ValueString(),
		Key:         plan.Key.ValueString(),
		Description: strPtr(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update permission", err.Error())
		return
	}

	perm, err := r.client.FindPermissionByID(ctx, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read permission after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, permissionModelFrom(perm, &plan))...)
}

func (r *permissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_permission.PermissionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeletePermission(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete permission", err.Error())
	}
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func permissionModelFrom(perm *client.Permission, prior *resource_permission.PermissionModel) *resource_permission.PermissionModel {
	m := *prior
	m.Id = types.StringValue(perm.ID)
	m.Key = types.StringValue(perm.Key)
	m.Name = types.StringValue(perm.Name)
	// Preserve a null description when the API returns the empty string.
	if !(prior.Description.IsNull() && perm.Description == "") {
		m.Description = types.StringValue(perm.Description)
	}
	if m.Description.IsUnknown() {
		m.Description = types.StringValue(perm.Description)
	}
	return &m
}

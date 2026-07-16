package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/timwis/terraform-provider-kinde/internal/client"
	"github.com/timwis/terraform-provider-kinde/internal/provider/resource_webhook"
)

var (
	_ resource.Resource                = (*webhookResource)(nil)
	_ resource.ResourceWithConfigure   = (*webhookResource)(nil)
	_ resource.ResourceWithImportState = (*webhookResource)(nil)
)

// NewWebhookResource returns the kinde_webhook resource.
func NewWebhookResource() resource.Resource {
	return &webhookResource{}
}

type webhookResource struct {
	client *client.Client
}

func (r *webhookResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (r *webhookResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_webhook.WebhookResourceSchema(ctx)
	s.MarkdownDescription = "Manages a Kinde webhook subscription. The endpoint URL cannot be changed after creation."
	// The update endpoint does not accept a new endpoint URL.
	requiresReplace(s.Attributes, "endpoint")
	useStateForUnknown(s.Attributes, "id")
	useStateForUnknownKeepNull(s.Attributes, "description")
	resp.Schema = s
}

func (r *webhookResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *webhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resource_webhook.WebhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	eventTypes, diags := stringsFromList(ctx, plan.EventTypes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateWebhook(ctx, client.CreateWebhookRequest{
		Name:        plan.Name.ValueString(),
		Endpoint:    plan.Endpoint.ValueString(),
		EventTypes:  eventTypes,
		Description: strPtr(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create webhook", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, created.ID, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read webhook after create", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *webhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resource_webhook.WebhookModel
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
		resp.Diagnostics.AddError("Unable to read webhook", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *webhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resource_webhook.WebhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	eventTypes, diags := stringsFromList(ctx, plan.EventTypes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.UpdateWebhook(ctx, plan.Id.ValueString(), client.UpdateWebhookRequest{
		Name:        plan.Name.ValueString(),
		EventTypes:  eventTypes,
		Description: strPtr(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update webhook", err.Error())
		return
	}

	state, err := r.readIntoModel(ctx, plan.Id.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read webhook after update", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *webhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resource_webhook.WebhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteWebhook(ctx, state.Id.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete webhook", err.Error())
	}
}

func (r *webhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *webhookResource) readIntoModel(ctx context.Context, id string, prior *resource_webhook.WebhookModel) (*resource_webhook.WebhookModel, error) {
	hook, err := r.client.GetWebhook(ctx, id)
	if err != nil {
		return nil, err
	}

	m := *prior
	m.Id = types.StringValue(hook.ID)
	m.Name = types.StringValue(hook.Name)
	m.Endpoint = types.StringValue(hook.Endpoint)
	m.Description = types.StringPointerValue(hook.Description)
	if prior.Description.IsNull() && hook.Description != nil && *hook.Description == "" {
		m.Description = types.StringNull()
	}

	eventTypes, diags := listFromStrings(ctx, hook.EventTypes)
	if diags.HasError() {
		return nil, errors.New(diagsError(diags))
	}
	m.EventTypes = eventTypes
	return &m, nil
}

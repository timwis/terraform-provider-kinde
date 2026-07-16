package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// The generated schema files must not be edited by hand, so plan modifiers
// are attached here after the fact.

// requiresReplace adds a RequiresReplace plan modifier to the named
// attributes. Panics on unknown attributes or unsupported types so that a
// schema regeneration that drops an attribute fails loudly in tests.
func requiresReplace(attrs map[string]schema.Attribute, names ...string) {
	for _, name := range names {
		switch a := mustAttr(attrs, name).(type) {
		case schema.StringAttribute:
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
			attrs[name] = a
		case schema.BoolAttribute:
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.RequiresReplace())
			attrs[name] = a
		case schema.ListAttribute:
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.RequiresReplace())
			attrs[name] = a
		default:
			panic(fmt.Sprintf("requiresReplace: unsupported attribute type %T for %q", a, name))
		}
	}
}

// useStateForUnknown adds a UseStateForUnknown plan modifier to the named
// attributes.
func useStateForUnknown(attrs map[string]schema.Attribute, names ...string) {
	for _, name := range names {
		switch a := mustAttr(attrs, name).(type) {
		case schema.StringAttribute:
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.UseStateForUnknown())
			attrs[name] = a
		case schema.BoolAttribute:
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.UseStateForUnknown())
			attrs[name] = a
		case schema.ListAttribute:
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.UseStateForUnknown())
			attrs[name] = a
		default:
			panic(fmt.Sprintf("useStateForUnknown: unsupported attribute type %T for %q", a, name))
		}
	}
}

// useStateForUnknownKeepNull adds a plan modifier that, on updates, replaces
// an unknown planned value with the prior state value even when that value is
// null. The framework plans every computed attribute with a null config as
// "(known after apply)" whenever anything changes; for attributes the API
// only changes in response to configuration, that is pure noise. Unlike
// UseStateForUnknown this also keeps a null prior, so attributes that were
// never set stay null in the plan. Do not use it for attributes the server
// derives from other attributes (e.g. suspended_on from is_suspended), which
// genuinely can change during an apply.
func useStateForUnknownKeepNull(attrs map[string]schema.Attribute, names ...string) {
	m := useStateForUnknownKeepNullModifier{}
	for _, name := range names {
		switch a := mustAttr(attrs, name).(type) {
		case schema.StringAttribute:
			a.PlanModifiers = append(a.PlanModifiers, m)
			attrs[name] = a
		case schema.BoolAttribute:
			a.PlanModifiers = append(a.PlanModifiers, m)
			attrs[name] = a
		case schema.Int64Attribute:
			a.PlanModifiers = append(a.PlanModifiers, m)
			attrs[name] = a
		case schema.ListAttribute:
			a.PlanModifiers = append(a.PlanModifiers, m)
			attrs[name] = a
		default:
			panic(fmt.Sprintf("useStateForUnknownKeepNull: unsupported attribute type %T for %q", a, name))
		}
	}
}

type useStateForUnknownKeepNullModifier struct{}

func (m useStateForUnknownKeepNullModifier) Description(ctx context.Context) string {
	return "Once set, the value of this attribute in state will not change unless configured."
}

func (m useStateForUnknownKeepNullModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useStateForUnknownKeepNullModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return // create or destroy
	}
	if !resp.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.PlanValue = req.StateValue
}

func (m useStateForUnknownKeepNullModifier) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if !resp.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.PlanValue = req.StateValue
}

func (m useStateForUnknownKeepNullModifier) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if !resp.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.PlanValue = req.StateValue
}

func (m useStateForUnknownKeepNullModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if !resp.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.PlanValue = req.StateValue
}

func mustAttr(attrs map[string]schema.Attribute, name string) schema.Attribute {
	a, ok := attrs[name]
	if !ok {
		panic(fmt.Sprintf("schema has no attribute %q; was the generated code regenerated with different mappings?", name))
	}
	return a
}

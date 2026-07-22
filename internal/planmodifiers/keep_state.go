// Package planmodifiers contains custom plan modifiers referenced by the
// generated schema code. They are attached to attributes declaratively via
// the plan-modifier rules in tools/specflatten.
package planmodifiers

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// KeepStateForUnknown returns a plan modifier that copies the state value
// (even a null one) into the plan whenever the attribute would otherwise be
// "(known after apply)". The framework plans every computed attribute without
// configuration as unknown on any update; for attributes the server never
// changes on its own, that is pure noise. Unlike UseStateForUnknown this also
// keeps null state values, so attributes that were never set stay null in the
// plan instead of showing as unknown.
//
// Only use this for attributes whose value cannot change as a side effect of
// an update; for derived attributes use KeepStateForUnknownUnless.
func KeepStateForUnknown() KeepStateModifier {
	return KeepStateModifier{}
}

// KeepStateForUnknownUnless is KeepStateForUnknown for attributes the server
// derives from other attributes (e.g. color_scheme follows theme_code): the
// state value is kept only while every named driver attribute is unchanged in
// the plan, and the attribute stays unknown when a driver changes.
func KeepStateForUnknownUnless(drivers ...string) KeepStateModifier {
	return KeepStateModifier{drivers: drivers}
}

// KeepStateModifier implements KeepStateForUnknown for every attribute type
// it is used with.
type KeepStateModifier struct {
	drivers []string
}

func (m KeepStateModifier) Description(ctx context.Context) string {
	return m.MarkdownDescription(ctx)
}

func (m KeepStateModifier) MarkdownDescription(context.Context) string {
	if len(m.drivers) > 0 {
		return fmt.Sprintf("Keeps the prior state value instead of planning \"known after apply\", unless %s changes.", strings.Join(m.drivers, " or "))
	}
	return "Keeps the prior state value (including null) instead of planning \"known after apply\"."
}

// keep reports whether the plan value should be replaced with the state
// value: only on updates, only when the plan is unknown with no configured
// value, and only while no driver attribute is changing. Drivers are compared
// via the config (not the plan) because other attributes' plan values may
// still be unknown when this modifier runs: a null config leaves the driver
// at its state value, a known config is compared against state, and an
// unknown config counts as a change.
func (m KeepStateModifier) keep(state tfsdk.State, config tfsdk.Config, planValue, configValue interface{ IsUnknown() bool }) bool {
	if state.Raw.IsNull() { // create (or re-create): computed values are genuinely unknown
		return false
	}
	if !planValue.IsUnknown() || configValue.IsUnknown() {
		return false
	}
	if len(m.drivers) == 0 {
		return true
	}
	var configAttrs, stateAttrs map[string]tftypes.Value
	if err := config.Raw.As(&configAttrs); err != nil {
		return false
	}
	if err := state.Raw.As(&stateAttrs); err != nil {
		return false
	}
	for _, d := range m.drivers {
		cv := configAttrs[d]
		if cv.IsNull() {
			continue // not configured: the driver keeps its state value
		}
		if !cv.IsKnown() || !cv.Equal(stateAttrs[d]) {
			return false
		}
	}
	return true
}

func (m KeepStateModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if m.keep(req.State, req.Config, req.PlanValue, req.ConfigValue) {
		resp.PlanValue = req.StateValue
	}
}

func (m KeepStateModifier) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if m.keep(req.State, req.Config, req.PlanValue, req.ConfigValue) {
		resp.PlanValue = req.StateValue
	}
}

func (m KeepStateModifier) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if m.keep(req.State, req.Config, req.PlanValue, req.ConfigValue) {
		resp.PlanValue = req.StateValue
	}
}

func (m KeepStateModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if m.keep(req.State, req.Config, req.PlanValue, req.ConfigValue) {
		resp.PlanValue = req.StateValue
	}
}

func (m KeepStateModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if m.keep(req.State, req.Config, req.PlanValue, req.ConfigValue) {
		resp.PlanValue = req.StateValue
	}
}
